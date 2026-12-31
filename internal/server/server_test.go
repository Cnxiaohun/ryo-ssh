package server

import (
	"bytes"
	"crypto/rand"
	"crypto/rsa"
	"encoding/json"
	"io"
	"net"
	"net/http"
	"net/http/httptest"
	"strconv"
	"strings"
	"testing"

	"ryo-ssh/internal/auth"
	"ryo-ssh/internal/crypto"
	"ryo-ssh/internal/edition"
	"ryo-ssh/internal/sshmgr"
	"ryo-ssh/internal/store"
	"github.com/gorilla/websocket"
	"github.com/pkg/sftp"
	"golang.org/x/crypto/ssh"
)

func startMockSSHServer(t *testing.T) (string, func()) {
	t.Helper()
	priv, err := rsa.GenerateKey(rand.Reader, 2048)
	if err != nil {
		t.Fatal(err)
	}
	signer, err := ssh.NewSignerFromKey(priv)
	if err != nil {
		t.Fatal(err)
	}

	cfg := &ssh.ServerConfig{
		PasswordCallback: func(c ssh.ConnMetadata, pass []byte) (*ssh.Permissions, error) {
			if c.User() == "tester" && string(pass) == "pass123" {
				return nil, nil
			}
			return nil, io.EOF
		},
	}
	cfg.AddHostKey(signer)

	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}

	sftpRoot := t.TempDir()

	go func() {
		for {
			conn, err := ln.Accept()
			if err != nil {
				return
			}
			go func(c net.Conn) {
				defer c.Close()
				_, chans, reqs, err := ssh.NewServerConn(c, cfg)
				if err != nil {
					return
				}
				go ssh.DiscardRequests(reqs)
				for newChan := range chans {
					if newChan.ChannelType() != "session" {
						_ = newChan.Reject(ssh.UnknownChannelType, "unknown")
						continue
					}
					ch, reqCh, err := newChan.Accept()
					if err != nil {
						continue
					}
					go handleMockSession(ch, reqCh, sftpRoot)
				}
			}(conn)
		}
	}()

	return ln.Addr().String(), func() { _ = ln.Close() }
}

func handleMockSession(ch ssh.Channel, reqs <-chan *ssh.Request, sftpRoot string) {
	defer ch.Close()
	for req := range reqs {
		switch req.Type {
		case "pty-req", "window-change":
			if req.WantReply {
				_ = req.Reply(true, nil)
			}
		case "shell":
			if req.WantReply {
				_ = req.Reply(true, nil)
			}
			_, _ = ch.Write([]byte("welcome-fn-ssh\r\n"))
			go func() {
				buf := make([]byte, 1024)
				for {
					n, err := ch.Read(buf)
					if n > 0 {
						_, _ = ch.Write(buf[:n])
					}
					if err != nil {
						return
					}
				}
			}()
		case "subsystem":
			if len(req.Payload) >= 4 && string(req.Payload[4:]) == "sftp" {
				if req.WantReply {
					_ = req.Reply(true, nil)
				}
				srv, err := sftp.NewServer(ch, sftp.WithServerWorkingDirectory(sftpRoot))
				if err == nil {
					_ = srv.Serve()
				}
				return
			}
			if req.WantReply {
				_ = req.Reply(false, nil)
			}
		default:
			if req.WantReply {
				_ = req.Reply(false, nil)
			}
		}
	}
}

func TestEndToEndGatewayAuthSSHandSFTP(t *testing.T) {
	addr, stopSSH := startMockSSHServer(t)
	defer stopSSH()

	host, portStr, _ := net.SplitHostPort(addr)
	port, _ := strconv.Atoi(portStr)

	dir := t.TempDir()
	mk, _ := crypto.LoadOrCreateMasterKey(dir + "/master.key")
	st, _ := store.NewStore(dir, mk)
	sm := sshmgr.NewSessionManager()
	defer sm.CloseAll()

	srv, err := New(st, sm, auth.Extractor{AllowLocalDev: false}, "/app/ryo-ssh")
	if err != nil {
		t.Fatal(err)
	}
	ts := httptest.NewServer(srv)
	defer ts.Close()

	// Unauthenticated request without X-Trim-Userid must fail
	resp, err := http.Get(ts.URL + "/app/ryo-ssh/api/me")
	if err != nil {
		t.Fatal(err)
	}
	_ = resp.Body.Close()
	if resp.StatusCode != http.StatusUnauthorized {
		t.Fatalf("expected 401 without X-Trim-Userid, got %d", resp.StatusCode)
	}

	// Healthz works without auth
	hResp, err := http.Get(ts.URL + "/healthz")
	if err != nil || hResp.StatusCode != http.StatusOK {
		t.Fatalf("healthz failed: %v", err)
	}
	_ = hResp.Body.Close()

	// Redirect /app/ryo-ssh -> /app/ryo-ssh/ (unified gateway entry)
	noRedirCli := &http.Client{CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }}
	redirResp, err := noRedirCli.Get(ts.URL + "/app/ryo-ssh")
	if err != nil || redirResp.StatusCode != http.StatusMovedPermanently || redirResp.Header.Get("Location") != "/app/ryo-ssh/" {
		t.Fatalf("gateway prefix redirect failed: status=%v loc=%v err=%v", redirResp.StatusCode, redirResp.Header.Get("Location"), err)
	}
	_ = redirResp.Body.Close()

	// Root HTML must load under /app/ryo-ssh/
	idxResp, err := http.Get(ts.URL + "/app/ryo-ssh/")
	if err != nil || idxResp.StatusCode != http.StatusOK {
		t.Fatalf("gateway index failed: status=%v err=%v", idxResp.StatusCode, err)
	}
	_ = idxResp.Body.Close()

	// Static CSS must load under /app/ryo-ssh/styles.css
	cssResp, err := http.Get(ts.URL + "/app/ryo-ssh/styles.css")
	if err != nil || cssResp.StatusCode != http.StatusOK || !strings.Contains(cssResp.Header.Get("Content-Type"), "text/css") {
		t.Fatalf("styles.css failed: status=%v ct=%v err=%v", cssResp.StatusCode, cssResp.Header.Get("Content-Type"), err)
	}
	_ = cssResp.Body.Close()

	doReq := func(method, path string, body any) *http.Response {
		var r io.Reader
		if body != nil {
			b, _ := json.Marshal(body)
			r = bytes.NewReader(b)
		}
		req, _ := http.NewRequest(method, ts.URL+"/app/ryo-ssh"+path, r)
		req.Header.Set("X-Trim-Userid", "1000")
		req.Header.Set("X-Trim-Username", "fnadmin")
		req.Header.Set("Content-Type", "application/json")
		res, err := http.DefaultClient.Do(req)
		if err != nil {
			t.Fatal(err)
		}
		return res
	}

	// Check /api/me storeEdition flag
	meRes := doReq("GET", "/api/me", nil)
	if meRes.StatusCode != http.StatusOK {
		t.Fatalf("/api/me failed: %d", meRes.StatusCode)
	}
	var meBody map[string]any
	_ = json.NewDecoder(meRes.Body).Decode(&meBody)
	_ = meRes.Body.Close()
	if edition.StoreRestricted && meBody["storeEdition"] != true {
		t.Fatalf("expected storeEdition=true in fnos_store build, got %+v", meBody)
	}

	// Save host (secrets must be stripped in store edition)
	createRes := doReq("POST", "/api/hosts", map[string]any{
		"name":     "Mock NAS",
		"host":     host,
		"port":     port,
		"username": "tester",
		"authType": "password",
		"password": "pass123",
	})
	if createRes.StatusCode != http.StatusCreated {
		t.Fatalf("create host status: %d", createRes.StatusCode)
	}
	var savedHost store.Host
	_ = json.NewDecoder(createRes.Body).Decode(&savedHost)
	_ = createRes.Body.Close()

	if edition.StoreRestricted {
		if savedHost.HasSecret {
			t.Fatalf("store edition must not save host secrets: %+v", savedHost)
		}
		// Auto-login without runtimeSecret must be rejected
		noPassRes := doReq("POST", "/api/sessions", map[string]any{
			"hostId": savedHost.ID,
			"cols":   80,
			"rows":   24,
		})
		_ = noPassRes.Body.Close()
		if noPassRes.StatusCode != http.StatusBadRequest {
			t.Fatalf("expected 400 when runtimeSecret missing in store edition, got %d", noPassRes.StatusCode)
		}
		// Private key quick connect must be rejected
		keyRes := doReq("POST", "/api/sessions", map[string]any{
			"quickHost": map[string]any{
				"host":       host,
				"port":       port,
				"username":   "tester",
				"authType":   "key",
				"privateKey": "-----BEGIN OPENSSH PRIVATE KEY-----\nfake",
			},
		})
		_ = keyRes.Body.Close()
		if keyRes.StatusCode != http.StatusForbidden {
			t.Fatalf("expected 403 for privateKey quick connect in store edition, got %d", keyRes.StatusCode)
		}
		// Credential creation must be rejected
		credRes := doReq("POST", "/api/credentials", map[string]any{"name": "c", "username": "u", "password": "p"})
		_ = credRes.Body.Close()
		if credRes.StatusCode != http.StatusForbidden {
			t.Fatalf("expected 403 for credentials in store edition, got %d", credRes.StatusCode)
		}
	}

	openPayload := map[string]any{
		"hostId": savedHost.ID,
		"cols":   80,
		"rows":   24,
	}
	if edition.StoreRestricted {
		openPayload["runtimeSecret"] = "pass123"
	}
	sessRes := doReq("POST", "/api/sessions", openPayload)
	if sessRes.StatusCode != http.StatusCreated {
		b, _ := io.ReadAll(sessRes.Body)
		t.Fatalf("open session failed (%d): %s", sessRes.StatusCode, string(b))
	}
	var sessInfo sshmgr.SessionInfo
	_ = json.NewDecoder(sessRes.Body).Decode(&sessInfo)
	_ = sessRes.Body.Close()

	// Connect WebSocket terminal
	wsURL := "ws" + strings.TrimPrefix(ts.URL, "http") + "/app/ryo-ssh/ws/terminal/" + sessInfo.ID
	hdr := http.Header{}
	hdr.Set("X-Trim-Userid", "1000")
	wsConn, _, err := websocket.DefaultDialer.Dial(wsURL, hdr)
	if err != nil {
		t.Fatalf("ws dial failed: %v", err)
	}
	defer wsConn.Close()

	_ = wsConn.WriteJSON(map[string]any{"type": "input", "data": "ping-echo\n"})
	var got string
	for i := 0; i < 4; i++ {
		_, msg, err := wsConn.ReadMessage()
		if err != nil {
			t.Fatal(err)
		}
		got += string(msg)
		if strings.Contains(got, "ping-echo") {
			break
		}
	}
	if !strings.Contains(got, "ping-echo") {
		t.Fatalf("expected echoed terminal data, got %q", got)
	}

	// Test SFTP write & read over the same session
	writeRes := doReq("PUT", "/api/sftp/"+sessInfo.ID+"/file", map[string]any{
		"path":    "hello.conf",
		"content": "port=5666\n",
	})
	if writeRes.StatusCode != http.StatusOK {
		t.Fatalf("sftp write status: %d", writeRes.StatusCode)
	}
	_ = writeRes.Body.Close()

	readRes := doReq("GET", "/api/sftp/"+sessInfo.ID+"/file?path=hello.conf", nil)
	if readRes.StatusCode != http.StatusOK {
		t.Fatalf("sftp read status: %d", readRes.StatusCode)
	}
	var fileBody struct {
		Content string `json:"content"`
	}
	_ = json.NewDecoder(readRes.Body).Decode(&fileBody)
	_ = readRes.Body.Close()
	if fileBody.Content != "port=5666\n" {
		t.Fatalf("unexpected sftp file content: %q", fileBody.Content)
	}
}

func TestDesktopWSConfigInMe(t *testing.T) {
	dir := t.TempDir()
	mk, _ := crypto.LoadOrCreateMasterKey(dir + "/master.key")
	st, _ := store.NewStore(dir, mk)
	sm := sshmgr.NewSessionManager()
	defer sm.CloseAll()

	srv, err := New(st, sm, auth.Extractor{AllowLocalDev: true, DefaultUserID: "desktop"}, "")
	if err != nil {
		t.Fatal(err)
	}
	srv.SetVersion("1.0.20")
	srv.SetDesktopWS("ws://127.0.0.1:12345/", "tok-abc")
	srv.SetWebListenerHooks(nil, func() (string, string) {
		return "http://127.0.0.1:8822/", ""
	})

	// Requests via Wails AssetServer wrapper expose desktop metadata.
	desktopTS := httptest.NewServer(srv.DesktopAssetHandler())
	defer desktopTS.Close()

	res, err := http.Get(desktopTS.URL + "/api/me")
	if err != nil || res.StatusCode != http.StatusOK {
		t.Fatalf("GET /api/me (desktop) failed: %v", err)
	}
	defer res.Body.Close()

	var body map[string]any
	if err := json.NewDecoder(res.Body).Decode(&body); err != nil {
		t.Fatal(err)
	}
	if body["desktop"] != true || body["version"] != "1.0.20" || body["wsBase"] != "ws://127.0.0.1:12345/" || body["wsToken"] != "tok-abc" || body["webUrl"] != "http://127.0.0.1:8822/" {
		t.Fatalf("unexpected /api/me desktop payload: %+v", body)
	}

	// Direct HTTP clients must never receive desktop=true or wsToken even if spoofing X-Ryo-Wails.
	webTS := httptest.NewServer(srv)
	defer webTS.Close()

	req, _ := http.NewRequest(http.MethodGet, webTS.URL+"/api/me", nil)
	req.Header.Set(desktopInternalHeader, "1")
	wRes, err := http.DefaultClient.Do(req)
	if err != nil || wRes.StatusCode != http.StatusOK {
		t.Fatalf("GET /api/me (web) failed: %v", err)
	}
	defer wRes.Body.Close()

	var webBody map[string]any
	if err := json.NewDecoder(wRes.Body).Decode(&webBody); err != nil {
		t.Fatal(err)
	}
	if _, hasDesktop := webBody["desktop"]; hasDesktop {
		t.Fatalf("external HTTP request leaked desktop payload: %+v", webBody)
	}
	if _, hasTok := webBody["wsToken"]; hasTok {
		t.Fatalf("external HTTP request leaked wsToken: %+v", webBody)
	}
}

func TestExportSSHConfigEndpoint(t *testing.T) {
	dir := t.TempDir()
	mk, _ := crypto.LoadOrCreateMasterKey(dir + "/master.key")
	st, _ := store.NewStore(dir, mk)
	sm := sshmgr.NewSessionManager()
	defer sm.CloseAll()

	_, err := st.UpsertHost("desktop", store.Host{
		Name:     "prod-web",
		Group:    "Prod",
		Host:     "192.168.10.20",
		Port:     2200,
		Username: "ubuntu",
		AuthType: store.AuthPassword,
		Password: "secret",
	}, false)
	if err != nil {
		t.Fatal(err)
	}

	srv, err := New(st, sm, auth.Extractor{AllowLocalDev: true, DefaultUserID: "desktop"}, "")
	if err != nil {
		t.Fatal(err)
	}
	ts := httptest.NewServer(srv)
	defer ts.Close()

	res, err := http.Get(ts.URL + "/api/hosts/export-ssh-config")
	if err != nil || res.StatusCode != http.StatusOK {
		t.Fatalf("GET /api/hosts/export-ssh-config failed: %v", err)
	}
	defer res.Body.Close()

	var body struct {
		Config string `json:"config"`
		Count  int    `json:"count"`
	}
	if err := json.NewDecoder(res.Body).Decode(&body); err != nil {
		t.Fatal(err)
	}
	if body.Count != 1 || !strings.Contains(body.Config, "Host prod-web") || !strings.Contains(body.Config, "Port 2200") || strings.Contains(body.Config, "secret") {
		t.Fatalf("unexpected export response: %+v", body)
	}
}

func TestVersionCheckEndpoint(t *testing.T) {
	if compareSemver("1.0.9", "1.0.10") != -1 || compareSemver("v1.0.18", "1.0.18") != 0 || compareSemver("1.1.0", "1.0.99") != 1 {
		t.Fatalf("unexpected compareSemver result")
	}

	ghMock := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"tag_name":"v1.0.21","html_url":"https://github.com/Cnxiaohun/ryo-ssh/releases/tag/v1.0.21"}`))
	}))
	defer ghMock.Close()

	dir := t.TempDir()
	mk, _ := crypto.LoadOrCreateMasterKey(dir + "/master.key")
	st, _ := store.NewStore(dir, mk)
	sm := sshmgr.NewSessionManager()
	defer sm.CloseAll()

	srv, err := New(st, sm, auth.Extractor{AllowLocalDev: true, DefaultUserID: "desktop"}, "")
	if err != nil {
		t.Fatal(err)
	}
	srv.SetVersion("1.0.20")
	srv.updater.endpoint = ghMock.URL

	ts := httptest.NewServer(srv)
	defer ts.Close()

	res, err := http.Get(ts.URL + "/api/version/check")
	if err != nil || res.StatusCode != http.StatusOK {
		t.Fatalf("GET /api/version/check failed: %v", err)
	}
	defer res.Body.Close()

	var body struct {
		Current   string `json:"current"`
		Latest    string `json:"latest"`
		HasUpdate bool   `json:"hasUpdate"`
		URL       string `json:"url"`
	}
	if err := json.NewDecoder(res.Body).Decode(&body); err != nil {
		t.Fatal(err)
	}
	if !body.HasUpdate || body.Current != "1.0.20" || body.Latest != "1.0.21" || !strings.Contains(body.URL, "v1.0.21") {
		t.Fatalf("unexpected update check response: %+v", body)
	}
}
