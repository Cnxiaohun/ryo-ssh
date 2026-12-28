//go:build windows

package main

import (
	"context"
	"crypto/subtle"
	"embed"
	"encoding/hex"
	"fmt"
	"io/fs"
	"log"
	"net"
	"net/http"
	"os"
	"path/filepath"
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

var appVersion = "1.0.17"

func main() {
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
			Handler: srv,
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
			_ = wsHTTP.Shutdown(shutCtx)
		},
	})
	if err != nil {
		log.Fatalf("wails run: %v", err)
	}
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
