//go:build windows

package main

import (
	"context"
	"crypto/subtle"
	"embed"
	"encoding/hex"
	"flag"
	"fmt"
	"io/fs"
	"log"
	"net"
	"net/http"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/wailsapp/wails/v2"
	"github.com/wailsapp/wails/v2/pkg/options"
	"github.com/wailsapp/wails/v2/pkg/options/assetserver"
	"github.com/wailsapp/wails/v2/pkg/options/windows"

	"ryo-ssh/internal/auth"
	"ryo-ssh/internal/crypto"
	"ryo-ssh/internal/server"
	"ryo-ssh/internal/sshmgr"
	"ryo-ssh/internal/store"
	"ryo-ssh/internal/web"
)

//go:embed appicon.png
var appIcon []byte

// keep embed import active even if unused
var _ embed.FS

var appVersion = "1.0.18"

func main() {
	var (
		listenFlag = flag.String("listen", "", "Optional HTTP listen address (e.g. 127.0.0.1:8822, 0.0.0.0:8822, or off)")
		noWeb      = flag.Bool("no-web", false, "Disable the optional HTTP web listener for this run")
	)
	flag.Parse()
	baseDir, err := resolveDesktopDataDir()
	if err != nil {
		log.Fatalf("resolve config dir: %v", err)
	}
	dataDir := filepath.Join(baseDir, "data")
	keyPath := filepath.Join(baseDir, "master.key")

	masterKey, err := crypto.LoadOrCreateMasterKey(keyPath)
	if err != nil {
		log.Fatalf("load master key: %v", err)
	}
	st, err := store.NewStore(dataDir, masterKey)
	if err != nil {
		log.Fatalf("init store: %v", err)
	}

	rawTok, err := crypto.RandomBytes(32)
	if err != nil {
		log.Fatalf("generate ws token: %v", err)
	}
	wsToken := hex.EncodeToString(rawTok)

	sm := sshmgr.NewSessionManager()
	srv, err := server.New(st, sm, auth.Extractor{
		AllowLocalDev: true,
		DefaultUserID: "desktop",
	}, "")
	if err != nil {
		log.Fatalf("init server: %v", err)
	}
	srv.SetVersion(appVersion)

	// Start an ephemeral localhost WebSocket listener protected by wsToken.
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		log.Fatalf("listen ws: %v", err)
	}
	wsBase := fmt.Sprintf("ws://%s/", ln.Addr().String())
	srv.SetDesktopWS(wsBase, wsToken)

	wsHTTP := &http.Server{
		ReadHeaderTimeout: 15 * time.Second,
		Handler: http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			tok := r.URL.Query().Get("token")
			if subtle.ConstantTimeCompare([]byte(tok), []byte(wsToken)) != 1 {
				http.Error(w, "unauthorized", http.StatusUnauthorized)
				return
			}
			srv.ServeHTTP(w, r)
		}),
	}
	go func() {
		_ = wsHTTP.Serve(ln)
	}()

	webMgr := newWebListenerManager(srv, strings.TrimSpace(*listenFlag), *noWeb)
	srv.SetWebListenerHooks(webMgr.ApplySettings, webMgr.Status)

	if _, settings, serr := st.VaultStatus("desktop"); serr == nil {
		_, _ = webMgr.ApplySettings(settings)
	} else {
		_, _ = webMgr.ApplySettings(store.UserSettings{})
	}

	staticAssets, err := fs.Sub(web.StaticFS, "static")
	if err != nil {
		log.Fatalf("static sub fs: %v", err)
	}

	err = wails.Run(&options.App{
		Title:            "Ryo SSH",
		Width:            1280,
		Height:           820,
		MinWidth:         840,
		MinHeight:        560,
		Frameless:        true,
		CSSDragProperty:  "--wails-draggable",
		CSSDragValue:     "drag",
		BackgroundColour: &options.RGBA{R: 9, G: 12, B: 18, A: 255},
		AssetServer: &assetserver.Options{
			Assets:  staticAssets,
			Handler: srv.DesktopAssetHandler(),
		},
		Windows: &windows.Options{
			WebviewIsTransparent:              false,
			WindowIsTranslucent:               false,
			DisableFramelessWindowDecorations: false,
			Theme:                             windows.Dark,
		},
		OnShutdown: func(ctx context.Context) {
			sm.CloseAll()
			shutCtx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
			defer cancel()
			webMgr.Stop(shutCtx)
			_ = wsHTTP.Shutdown(shutCtx)
		},
	})
	if err != nil {
		log.Fatalf("wails run: %v", err)
	}
}

type webListenerManager struct {
	srv      *server.Server
	cliAddr  string
	cliNoWeb bool

	mu         sync.Mutex
	activeAddr string
	activeURL  string
	lastErr    string
	ln         net.Listener
	httpSrv    *http.Server
}

func newWebListenerManager(srv *server.Server, cliAddr string, cliNoWeb bool) *webListenerManager {
	return &webListenerManager{
		srv:      srv,
		cliAddr:  cliAddr,
		cliNoWeb: cliNoWeb,
	}
}

func (m *webListenerManager) Status() (string, string) {
	m.mu.Lock()
	defer m.mu.Unlock()
	return m.activeURL, m.lastErr
}

func (m *webListenerManager) ApplySettings(st store.UserSettings) (string, string) {
	m.mu.Lock()
	defer m.mu.Unlock()

	targetAddr := m.resolveTargetAddrLocked(st)
	if targetAddr == m.activeAddr && (targetAddr == "" || m.httpSrv != nil) {
		return m.activeURL, m.lastErr
	}

	m.stopLocked(context.Background())
	if targetAddr == "" {
		m.activeAddr = ""
		m.activeURL = ""
		m.lastErr = ""
		return "", ""
	}

	ln, err := net.Listen("tcp", targetAddr)
	if err != nil {
		m.activeAddr = ""
		m.activeURL = ""
		m.lastErr = fmt.Sprintf("Web 监听启动失败 (%s): %v", targetAddr, err)
		log.Printf("%s", m.lastErr)
		return "", m.lastErr
	}

	httpSrv := &http.Server{
		ReadHeaderTimeout: 15 * time.Second,
		Handler:           m.srv,
	}
	m.ln = ln
	m.httpSrv = httpSrv
	m.activeAddr = targetAddr
	m.activeURL = formatWebURL(ln.Addr().String())
	m.lastErr = ""
	log.Printf("ryo-ssh desktop web listener active at %s", m.activeURL)

	go func(srv *http.Server, l net.Listener) {
		_ = srv.Serve(l)
	}(httpSrv, ln)

	return m.activeURL, ""
}

func (m *webListenerManager) Stop(ctx context.Context) {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.stopLocked(ctx)
}

func (m *webListenerManager) stopLocked(ctx context.Context) {
	if m.httpSrv != nil {
		shutCtx, cancel := context.WithTimeout(ctx, 2*time.Second)
		_ = m.httpSrv.Shutdown(shutCtx)
		cancel()
		m.httpSrv = nil
	}
	if m.ln != nil {
		_ = m.ln.Close()
		m.ln = nil
	}
}

func (m *webListenerManager) resolveTargetAddrLocked(st store.UserSettings) string {
	if m.cliNoWeb || strings.EqualFold(m.cliAddr, "off") || strings.EqualFold(m.cliAddr, "none") {
		return ""
	}
	if m.cliAddr != "" {
		return m.cliAddr
	}
	mode := st.WebListenMode
	if mode == "" {
		mode = "local"
	}
	if mode == "off" {
		return ""
	}
	port := st.WebListenPort
	if port <= 0 || port > 65535 {
		port = 8822
	}
	host := "127.0.0.1"
	if mode == "lan" {
		host = "0.0.0.0"
	}
	return net.JoinHostPort(host, strconv.Itoa(port))
}

func formatWebURL(addr string) string {
	host, port, err := net.SplitHostPort(addr)
	if err != nil {
		return "http://" + addr + "/"
	}
	if host == "" || host == "0.0.0.0" || host == "::" {
		host = "127.0.0.1"
	}
	return fmt.Sprintf("http://%s:%s/", host, port)
}

func resolveDesktopDataDir() (string, error) {
	cfgDir, err := os.UserConfigDir()
	if err != nil || cfgDir == "" {
		home, herr := os.UserHomeDir()
		if herr != nil {
			return "", herr
		}
		cfgDir = home
	}
	dir := filepath.Join(cfgDir, "ryo-ssh")
	if err := os.MkdirAll(dir, 0o700); err != nil {
		return "", err
	}
	return dir, nil
}
