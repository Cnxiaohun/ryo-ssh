package server

import (
	"net/http"

	"ryo-ssh/internal/auth"
	"ryo-ssh/internal/edition"
	"ryo-ssh/internal/store"
)

func (s *Server) handleMe(w http.ResponseWriter, r *http.Request, id auth.Identity) {
	locked, settings, err := s.store.VaultStatus(id.UserID)
	if err != nil {
		writeStoreErr(w, err)
		return
	}
	resp := map[string]any{
		"user":     id,
		"locked":   locked,
		"settings": settings,
	}
	if s.version != "" {
		resp["version"] = s.version
	}
	if edition.StoreRestricted {
		resp["storeEdition"] = true
	}
	if s.wsBase != "" && r.Header.Get(desktopInternalHeader) == "1" {
		resp["desktop"] = true
		resp["wsBase"] = s.wsBase
		resp["wsToken"] = s.wsToken
		if s.webStatus != nil {
			webURL, webErr := s.webStatus()
			if webURL != "" {
				resp["webUrl"] = webURL
			}
			if webErr != "" {
				resp["webErr"] = webErr
			}
		}
	}
	writeJSON(w, http.StatusOK, resp)
}

func (s *Server) handleVaultUnlock(w http.ResponseWriter, r *http.Request, id auth.Identity) {
	if edition.StoreRestricted {
		writeStoreErr(w, store.ErrStoreFeatureDisabled)
		return
	}
	var req struct {
		Passphrase string `json:"passphrase"`
	}
	if err := decodeJSON(r, &req); err != nil {
		writeError(w, http.StatusBadRequest, "invalid request body")
		return
	}
	if err := s.store.UnlockVault(id.UserID, req.Passphrase); err != nil {
		writeStoreErr(w, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"locked": false})
}

func (s *Server) handleVaultLock(w http.ResponseWriter, r *http.Request, id auth.Identity) {
	if edition.StoreRestricted {
		writeStoreErr(w, store.ErrStoreFeatureDisabled)
		return
	}
	s.store.LockVault(id.UserID)
	writeJSON(w, http.StatusOK, map[string]any{"locked": true})
}

func (s *Server) handleVaultLockConfig(w http.ResponseWriter, r *http.Request, id auth.Identity) {
	if edition.StoreRestricted {
		writeStoreErr(w, store.ErrStoreFeatureDisabled)
		return
	}
	var req struct {
		Enable     bool   `json:"enable"`
		Passphrase string `json:"passphrase"`
	}
	if err := decodeJSON(r, &req); err != nil {
		writeError(w, http.StatusBadRequest, "invalid request body")
		return
	}
	if err := s.store.ConfigureVaultLock(id.UserID, req.Enable, req.Passphrase); err != nil {
		writeStoreErr(w, err)
		return
	}
	locked, settings, err := s.store.VaultStatus(id.UserID)
	if err != nil {
		writeStoreErr(w, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"locked": locked, "settings": settings})
}

func (s *Server) handleUpdateSettings(w http.ResponseWriter, r *http.Request, id auth.Identity) {
	var req store.UserSettings
	if err := decodeJSON(r, &req); err != nil {
		writeError(w, http.StatusBadRequest, "invalid request body")
		return
	}
	st, err := s.store.UpdateSettings(id.UserID, req)
	if err != nil {
		writeStoreErr(w, err)
		return
	}
	if s.webSync != nil {
		webURL, webErr := s.webSync(st)
		writeJSON(w, http.StatusOK, map[string]any{
			"theme":               st.Theme,
			"terminalTheme":       st.TerminalTheme,
			"fontSize":            st.FontSize,
			"fontFamily":          st.FontFamily,
			"scrollback":          st.Scrollback,
			"monitorIntervalSec":  st.MonitorIntervalSec,
			"strictHostKeyVerify": st.StrictHostKeyVerify,
			"vaultLockEnabled":    st.VaultLockEnabled,
			"autoLockMinutes":     st.AutoLockMinutes,
			"webListenMode":       st.WebListenMode,
			"webListenPort":       st.WebListenPort,
			"language":            st.Language,
			"webUrl":              webURL,
			"webErr":              webErr,
		})
		return
	}
	writeJSON(w, http.StatusOK, st)
}

func (s *Server) handleListHosts(w http.ResponseWriter, r *http.Request, id auth.Identity) {
	hosts, err := s.store.ListHosts(id.UserID)
	if err != nil {
		writeStoreErr(w, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"hosts": hosts})
}

type hostPayload struct {
	store.Host
	ClearSecrets bool `json:"clearSecrets"`
}

func (s *Server) handleCreateHost(w http.ResponseWriter, r *http.Request, id auth.Identity) {
	var req hostPayload
	if err := decodeJSON(r, &req); err != nil {
		writeError(w, http.StatusBadRequest, "invalid request body")
		return
	}
	req.ID = ""
	saved, err := s.store.UpsertHost(id.UserID, req.Host, req.ClearSecrets)
	if err != nil {
		writeStoreErr(w, err)
		return
	}
	writeJSON(w, http.StatusCreated, saved)
}

func (s *Server) handleUpdateHost(w http.ResponseWriter, r *http.Request, id auth.Identity) {
	var req hostPayload
	if err := decodeJSON(r, &req); err != nil {
		writeError(w, http.StatusBadRequest, "invalid request body")
		return
	}
	req.ID = r.PathValue("id")
	saved, err := s.store.UpsertHost(id.UserID, req.Host, req.ClearSecrets)
	if err != nil {
		writeStoreErr(w, err)
		return
	}
	writeJSON(w, http.StatusOK, saved)
}

func (s *Server) handleDeleteHost(w http.ResponseWriter, r *http.Request, id auth.Identity) {
	if err := s.store.DeleteHost(id.UserID, r.PathValue("id")); err != nil {
		writeStoreErr(w, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"ok": true})
}

func (s *Server) handleImportSSHConfig(w http.ResponseWriter, r *http.Request, id auth.Identity) {
	var req struct {
		Config string `json:"config"`
	}
	if err := decodeJSON(r, &req); err != nil {
		writeError(w, http.StatusBadRequest, "invalid request body")
		return
	}
	created, err := s.store.ImportSSHConfig(id.UserID, req.Config)
	if err != nil {
		writeStoreErr(w, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"imported": created, "count": len(created)})
}

func (s *Server) handleExportSSHConfig(w http.ResponseWriter, r *http.Request, id auth.Identity) {
	cfg, count, err := s.store.ExportSSHConfig(id.UserID)
	if err != nil {
		writeStoreErr(w, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"config": cfg, "count": count})
}

func (s *Server) handleListCredentials(w http.ResponseWriter, r *http.Request, id auth.Identity) {
	creds, err := s.store.ListCredentials(id.UserID)
	if err != nil {
		writeStoreErr(w, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"credentials": creds})
}

func (s *Server) handleCreateCredential(w http.ResponseWriter, r *http.Request, id auth.Identity) {
	if edition.StoreRestricted {
		writeStoreErr(w, store.ErrStoreFeatureDisabled)
		return
	}
	var req store.Credential
	if err := decodeJSON(r, &req); err != nil {
		writeError(w, http.StatusBadRequest, "invalid request body")
		return
	}
	req.ID = ""
	saved, err := s.store.UpsertCredential(id.UserID, req)
	if err != nil {
		writeStoreErr(w, err)
		return
	}
	writeJSON(w, http.StatusCreated, saved)
}

func (s *Server) handleUpdateCredential(w http.ResponseWriter, r *http.Request, id auth.Identity) {
	if edition.StoreRestricted {
		writeStoreErr(w, store.ErrStoreFeatureDisabled)
		return
	}
	var req store.Credential
	if err := decodeJSON(r, &req); err != nil {
		writeError(w, http.StatusBadRequest, "invalid request body")
		return
	}
	req.ID = r.PathValue("id")
	saved, err := s.store.UpsertCredential(id.UserID, req)
	if err != nil {
		writeStoreErr(w, err)
		return
	}
	writeJSON(w, http.StatusOK, saved)
}

func (s *Server) handleDeleteCredential(w http.ResponseWriter, r *http.Request, id auth.Identity) {
	if edition.StoreRestricted {
		writeStoreErr(w, store.ErrStoreFeatureDisabled)
		return
	}
	if err := s.store.DeleteCredential(id.UserID, r.PathValue("id")); err != nil {
		writeStoreErr(w, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"ok": true})
}

func (s *Server) handleListSnippets(w http.ResponseWriter, r *http.Request, id auth.Identity) {
	list, err := s.store.ListSnippets(id.UserID)
	if err != nil {
		writeStoreErr(w, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"snippets": list})
}

func (s *Server) handleCreateSnippet(w http.ResponseWriter, r *http.Request, id auth.Identity) {
	var req store.Snippet
	if err := decodeJSON(r, &req); err != nil {
		writeError(w, http.StatusBadRequest, "invalid request body")
		return
	}
	req.ID = ""
	saved, err := s.store.UpsertSnippet(id.UserID, req)
	if err != nil {
		writeStoreErr(w, err)
		return
	}
	writeJSON(w, http.StatusCreated, saved)
}

func (s *Server) handleUpdateSnippet(w http.ResponseWriter, r *http.Request, id auth.Identity) {
	var req store.Snippet
	if err := decodeJSON(r, &req); err != nil {
		writeError(w, http.StatusBadRequest, "invalid request body")
		return
	}
	req.ID = r.PathValue("id")
	saved, err := s.store.UpsertSnippet(id.UserID, req)
	if err != nil {
		writeStoreErr(w, err)
		return
	}
	writeJSON(w, http.StatusOK, saved)
}

func (s *Server) handleDeleteSnippet(w http.ResponseWriter, r *http.Request, id auth.Identity) {
	if err := s.store.DeleteSnippet(id.UserID, r.PathValue("id")); err != nil {
		writeStoreErr(w, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"ok": true})
}

func (s *Server) handleListKnownHosts(w http.ResponseWriter, r *http.Request, id auth.Identity) {
	list, err := s.store.ListKnownHosts(id.UserID)
	if err != nil {
		writeStoreErr(w, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"knownHosts": list})
}

func (s *Server) handleDeleteKnownHost(w http.ResponseWriter, r *http.Request, id auth.Identity) {
	addr := r.URL.Query().Get("addr")
	keyType := r.URL.Query().Get("keyType")
	if addr == "" {
		writeError(w, http.StatusBadRequest, "addr is required")
		return
	}
	if err := s.store.DeleteKnownHost(id.UserID, addr, keyType); err != nil {
		writeStoreErr(w, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"ok": true})
}
