package main

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"log"
	"net"
	"net/http"
	"os"
	"os/exec"
	"os/signal"
	"path/filepath"
	"runtime"
	"strings"
	"syscall"
	"time"

	"ryo-ssh/internal/auth"
	"ryo-ssh/internal/crypto"
	"ryo-ssh/internal/server"
	"ryo-ssh/internal/sshmgr"
	"ryo-ssh/internal/store"
)

var appVersion = "1.0.19"

func main() {
	var (
		socketPath     = flag.String("socket", "", "Unix domain socket path to listen on")
		listenAddr     = flag.String("listen", "", "Optional TCP address to listen on (e.g. 127.0.0.1:8822)")
		dataDir        = flag.String("data", "./data", "Data directory for encrypted user vaults")
		keyPath        = flag.String("key", "", "Path to master key file (defaults to <data>/master.key)")
		gatewayPrefix  = flag.String("gateway-prefix", "/app/ryo-ssh", "fnOS unified gateway prefix")
		allowLocalDev  = flag.Bool("allow-local-dev", false, "Allow local requests without X-Trim-Userid header")
		openBrowser    = flag.Bool("open", false, "Open web UI in default browser after starting HTTP listener")
		healthcheck    = flag.String("healthcheck", "", "Probe healthz endpoint on given unix socket path or HTTP URL and exit")
		probeSocket    = flag.String("probe-socket", "", "Probe whether unix socket is actively accepting connections (0=live, 3=dead)")
	)
	flag.Parse()

	if *healthcheck != "" {
		os.Exit(runHealthcheck(*healthcheck))
	}
	if *probeSocket != "" {
		os.Exit(runProbeSocket(*probeSocket))
	}

	if *socketPath == "" && *listenAddr == "" {
		*listenAddr = "127.0.0.1:8822"
		*allowLocalDev = true
	}

	if *keyPath == "" {
		*keyPath = filepath.Join(*dataDir, "master.key")
	}

	masterKey, err := crypto.LoadOrCreateMasterKey(*keyPath)
	if err != nil {
		log.Fatalf("load master key: %v", err)
	}
	st, err := store.NewStore(*dataDir, masterKey)
	if err != nil {
		log.Fatalf("init store: %v", err)
	}

	sm := sshmgr.NewSessionManager()
	srv, err := server.New(st, sm, auth.Extractor{
		AllowLocalDev: *allowLocalDev,
		DefaultUserID: "local",
	}, *gatewayPrefix)
	if err != nil {
		log.Fatalf("init server: %v", err)
	}
	srv.SetVersion(appVersion)

	httpServer := &http.Server{
		Handler:           srv,
		ReadHeaderTimeout: 15 * time.Second,
	}

	var listeners []net.Listener
	if *socketPath != "" {
		if err := os.MkdirAll(filepath.Dir(*socketPath), 0o755); err != nil {
			log.Fatalf("mkdir socket dir: %v", err)
		}
		_ = os.Remove(*socketPath)
		ul, err := net.Listen("unix", *socketPath)
		if err != nil {
			log.Fatalf("listen unix %s: %v", *socketPath, err)
		}
		// Allow fnOS gateway (www-data / TrimApiUsers) to connect to app.sock.
		if err := os.Chmod(*socketPath, 0o666); err != nil {
			log.Printf("warning: chmod socket %s: %v", *socketPath, err)
		}
		listeners = append(listeners, ul)
		log.Printf("ryo-ssh listening on unix:%s (prefix=%s)", *socketPath, *gatewayPrefix)
	}
	if *listenAddr != "" {
		tl, err := net.Listen("tcp", *listenAddr)
		if err != nil {
			log.Fatalf("listen tcp %s: %v", *listenAddr, err)
		}
		listeners = append(listeners, tl)
		log.Printf("ryo-ssh v%s listening on http://%s", appVersion, tl.Addr().String())
		if *openBrowser {
			url := browserURLForListenAddr(tl.Addr().String())
			go func() {
				time.Sleep(250 * time.Millisecond)
				openSystemBrowser(url)
			}()
		}
	}

	errCh := make(chan error, len(listeners))
	for _, l := range listeners {
		ln := l
		go func() {
			if err := httpServer.Serve(ln); err != nil && !errors.Is(err, http.ErrServerClosed) {
				errCh <- err
			}
		}()
	}

	sigCh := make(chan os.Signal, 1)
	signal.Notify(sigCh, syscall.SIGINT, syscall.SIGTERM)

	select {
	case sig := <-sigCh:
		log.Printf("received signal %s, shutting down...", sig)
	case err := <-errCh:
		log.Printf("server error: %v", err)
	}

	sm.CloseAll()
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	_ = httpServer.Shutdown(ctx)
	if *socketPath != "" {
		_ = os.Remove(*socketPath)
	}
}

func runHealthcheck(target string) int {
	client := &http.Client{Timeout: 2 * time.Second}
	url := target
	if !strings.HasPrefix(target, "http://") && !strings.HasPrefix(target, "https://") {
		client.Transport = &http.Transport{
			DialContext: func(ctx context.Context, _, _ string) (net.Conn, error) {
				return net.DialTimeout("unix", target, 2*time.Second)
			},
		}
		url = "http://unix/healthz"
	}
	resp, err := client.Get(url)
	if err != nil {
		fmt.Fprintf(os.Stderr, "healthcheck failed: %v\n", err)
		return 1
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		fmt.Fprintf(os.Stderr, "healthcheck status: %d\n", resp.StatusCode)
		return 1
	}
	return 0
}

func browserURLForListenAddr(addr string) string {
	host, port, err := net.SplitHostPort(addr)
	if err != nil {
		return "http://" + addr
	}
	if host == "" || host == "0.0.0.0" || host == "::" {
		host = "127.0.0.1"
	}
	return fmt.Sprintf("http://%s:%s/", host, port)
}

func openSystemBrowser(url string) {
	var cmd *exec.Cmd
	switch runtime.GOOS {
	case "darwin":
		cmd = exec.Command("open", url)
	case "windows":
		cmd = exec.Command("rundll32", "url.dll,FileProtocolHandler", url)
	default:
		cmd = exec.Command("xdg-open", url)
	}
	_ = cmd.Start()
}

func runProbeSocket(sock string) int {
	conn, err := net.DialTimeout("unix", sock, time.Second)
	if err != nil {
		return 3
	}
	_ = conn.Close()
	return 0
}
