package server

import (
	"encoding/json"
	"errors"
	"io/fs"
	"net/http"
	"strings"

	"ryo-ssh/internal/auth"
	"ryo-ssh/internal/sshmgr"
	"ryo-ssh/internal/store"
	"ryo-ssh/internal/web"
)

type Server struct {
	store         *store.Store
	sessions      *sshmgr.SessionManager
	auth          auth.Extractor
	gatewayPrefix string
	wsBase        string
	wsToken       string
	version       string
	webSync       func(store.UserSettings) (string, string)
	webStatus     func() (string, string)
	updater       *updateChecker
	mux           *http.ServeMux
	staticHandler http.Handler
}

func (s *Server) SetDesktopWS(wsBase, wsToken string) {
	s.wsBase = wsBase
	s.wsToken = wsToken
}

func (s *Server) SetVersion(v string) {
	s.version = strings.TrimSpace(v)
}

func (s *Server) SetWebListenerHooks(syncFn func(store.UserSettings) (string, string), statusFn func() (string, string)) {
	s.webSync = syncFn
	s.webStatus = statusFn
}

const desktopInternalHeader = "X-Ryo-Wails"

// DesktopAssetHandler marks requests coming through the Wails AssetServer so external HTTP clients cannot spoof desktop mode.
func (s *Server) DesktopAssetHandler() http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		cloned := r.Clone(r.Context())
		cloned.Header.Set(desktopInternalHeader, "1")
		s.serveHTTP(w, cloned, true)
	})
}

type contextKey string

const identityKey contextKey = "fnssh_identity"

func New(st *store.Store, sm *sshmgr.SessionManager, extractor auth.Extractor, gatewayPrefix string) (*Server, error) {
	sub, err := fs.Sub(web.StaticFS, "static")
	if err != nil {
		return nil, err
	}
	if gatewayPrefix == "" {
		gatewayPrefix = "/app/ryo-ssh"
	}
	gatewayPrefix = strings.TrimSuffix(gatewayPrefix, "/")

	s := &Server{
		store:         st,
		sessions:      sm,
		auth:          extractor,
		gatewayPrefix: gatewayPrefix,
		updater:       newUpdateChecker(),
		mux:           http.NewServeMux(),
		staticHandler: http.FileServer(http.FS(sub)),
	}
	s.registerRoutes()
	return s, nil
}

func (s *Server) registerRoutes() {
	s.mux.HandleFunc("GET /healthz", func(w http.ResponseWriter, r *http.Request) {
		writeJSON(w, http.StatusOK, map[string]any{"ok": true, "service": "ryo-ssh"})
	})

	// Auth & Vault
	s.mux.HandleFunc("GET /api/me", s.withAuth(s.handleMe))
	s.mux.HandleFunc("GET /api/version/check", s.withAuth(s.handleCheckUpdate))
	s.mux.HandleFunc("POST /api/vault/unlock", s.withAuth(s.handleVaultUnlock))
	s.mux.HandleFunc("POST /api/vault/lock", s.withAuth(s.handleVaultLock))
	s.mux.HandleFunc("POST /api/vault/lock-config", s.withAuth(s.handleVaultLockConfig))
	s.mux.HandleFunc("PUT /api/settings", s.withAuth(s.handleUpdateSettings))

	// Hosts
	s.mux.HandleFunc("GET /api/hosts", s.withAuth(s.handleListHosts))
	s.mux.HandleFunc("POST /api/hosts", s.withAuth(s.handleCreateHost))
	s.mux.HandleFunc("PUT /api/hosts/{id}", s.withAuth(s.handleUpdateHost))
	s.mux.HandleFunc("DELETE /api/hosts/{id}", s.withAuth(s.handleDeleteHost))
	s.mux.HandleFunc("POST /api/hosts/import-ssh-config", s.withAuth(s.handleImportSSHConfig))
	s.mux.HandleFunc("GET /api/hosts/export-ssh-config", s.withAuth(s.handleExportSSHConfig))

	// Credentials
	s.mux.HandleFunc("GET /api/credentials", s.withAuth(s.handleListCredentials))
	s.mux.HandleFunc("POST /api/credentials", s.withAuth(s.handleCreateCredential))
	s.mux.HandleFunc("PUT /api/credentials/{id}", s.withAuth(s.handleUpdateCredential))
	s.mux.HandleFunc("DELETE /api/credentials/{id}", s.withAuth(s.handleDeleteCredential))

	// Snippets
	s.mux.HandleFunc("GET /api/snippets", s.withAuth(s.handleListSnippets))
	s.mux.HandleFunc("POST /api/snippets", s.withAuth(s.handleCreateSnippet))
	s.mux.HandleFunc("PUT /api/snippets/{id}", s.withAuth(s.handleUpdateSnippet))
	s.mux.HandleFunc("DELETE /api/snippets/{id}", s.withAuth(s.handleDeleteSnippet))

	// Known hosts
	s.mux.HandleFunc("GET /api/known-hosts", s.withAuth(s.handleListKnownHosts))
	s.mux.HandleFunc("DELETE /api/known-hosts", s.withAuth(s.handleDeleteKnownHost))

	// Sessions & SSH
	s.mux.HandleFunc("GET /api/sessions", s.withAuth(s.handleListSessions))
	s.mux.HandleFunc("POST /api/sessions", s.withAuth(s.handleOpenSession))
	s.mux.HandleFunc("DELETE /api/sessions/{id}", s.withAuth(s.handleCloseSession))
	s.mux.HandleFunc("POST /api/sessions/broadcast", s.withAuth(s.handleBroadcast))
	s.mux.HandleFunc("GET /api/sessions/{id}/metrics", s.withAuth(s.handleSessionMetrics))
	s.mux.HandleFunc("GET /ws/terminal/{id}", s.withAuth(s.handleTerminalWS))

	// SFTP
	s.mux.HandleFunc("GET /api/sftp/{id}/ls", s.withAuth(s.handleSFTPList))
	s.mux.HandleFunc("POST /api/sftp/{id}/mkdir", s.withAuth(s.handleSFTPMkdir))
	s.mux.HandleFunc("POST /api/sftp/{id}/rename", s.withAuth(s.handleSFTPRename))
	s.mux.HandleFunc("POST /api/sftp/{id}/chmod", s.withAuth(s.handleSFTPChmod))
	s.mux.HandleFunc("POST /api/sftp/{id}/rm", s.withAuth(s.handleSFTPRemove))
	s.mux.HandleFunc("GET /api/sftp/{id}/file", s.withAuth(s.handleSFTPReadFile))
	s.mux.HandleFunc("PUT /api/sftp/{id}/file", s.withAuth(s.handleSFTPWriteFile))
	s.mux.HandleFunc("GET /api/sftp/{id}/download", s.withAuth(s.handleSFTPDownload))
	s.mux.HandleFunc("POST /api/sftp/{id}/upload", s.withAuth(s.handleSFTPUpload))

	// Static SPA
	s.mux.HandleFunc("/", s.handleStatic)
}

func (s *Server) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	s.serveHTTP(w, r, false)
}

func (s *Server) serveHTTP(w http.ResponseWriter, r *http.Request, allowDesktopHeader bool) {
	if !allowDesktopHeader && r.Header.Get(desktopInternalHeader) != "" {
		cloned := r.Clone(r.Context())
		cloned.Header.Del(desktopInternalHeader)
		r = cloned
	}

	// Redirect /app/fn-ssh -> /app/fn-ssh/ so relative static assets resolve under /app/fn-ssh/.
	if s.gatewayPrefix != "" && r.URL.Path == s.gatewayPrefix && r.Method == http.MethodGet {
		target := s.gatewayPrefix + "/"
		if r.URL.RawQuery != "" {
			target += "?" + r.URL.RawQuery
		}
		http.Redirect(w, r, target, http.StatusMovedPermanently)
		return
	}

	// Strip optional fnOS gateway prefix if forwarded unstripped.
	if s.gatewayPrefix != "" && strings.HasPrefix(r.URL.Path, s.gatewayPrefix) {
		cloned := r.Clone(r.Context())
		trimmed := strings.TrimPrefix(r.URL.Path, s.gatewayPrefix)
		if trimmed == "" {
			trimmed = "/"
		}
		cloned.URL.Path = trimmed
		r = cloned
	}

	w.Header().Set("X-Content-Type-Options", "nosniff")
	w.Header().Set("Referrer-Policy", "no-referrer")
	s.mux.ServeHTTP(w, r)
}

func (s *Server) handleStatic(w http.ResponseWriter, r *http.Request) {
	if strings.HasPrefix(r.URL.Path, "/api/") || strings.HasPrefix(r.URL.Path, "/ws/") {
		writeError(w, http.StatusNotFound, "not found")
		return
	}
	if r.URL.Path == "/" || strings.HasSuffix(r.URL.Path, ".html") || strings.HasSuffix(r.URL.Path, ".js") || strings.HasSuffix(r.URL.Path, ".css") {
		if !strings.HasPrefix(r.URL.Path, "/vendor/") {
			w.Header().Set("Cache-Control", "no-store")
		}
	}
	s.staticHandler.ServeHTTP(w, r)
}

type authedHandler func(w http.ResponseWriter, r *http.Request, id auth.Identity)

func (s *Server) withAuth(fn authedHandler) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		id, ok := s.auth.FromRequest(r)
		if !ok {
			writeError(w, http.StatusUnauthorized, "missing fnOS gateway identity")
			return
		}
		fn(w, r, id)
	}
}

func writeJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(v)
}

func writeError(w http.ResponseWriter, status int, msg string) {
	writeJSON(w, status, map[string]any{"error": msg})
}

func writeStoreErr(w http.ResponseWriter, err error) {
	switch {
	case errors.Is(err, store.ErrVaultLocked):
		writeError(w, http.StatusLocked, "保险库已锁定，请先输入主密码解锁")
	case errors.Is(err, store.ErrInvalidPass):
		writeError(w, http.StatusUnauthorized, "主密码错误")
	case errors.Is(err, store.ErrNotFound):
		writeError(w, http.StatusNotFound, "记录不存在")
	case errors.Is(err, store.ErrCycleJumpHost):
		writeError(w, http.StatusBadRequest, "跳板机配置存在循环引用")
	case errors.Is(err, store.ErrStoreFeatureDisabled):
		writeError(w, http.StatusForbidden, err.Error())
	default:
		writeError(w, http.StatusBadRequest, err.Error())
	}
}

func decodeJSON(r *http.Request, dst any) error {
	defer r.Body.Close()
	dec := json.NewDecoder(http.MaxBytesReader(nil, r.Body, 4*1024*1024))
	return dec.Decode(dst)
}
