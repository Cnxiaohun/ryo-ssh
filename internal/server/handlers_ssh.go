package server

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"time"

	"ryo-ssh/internal/auth"
	"ryo-ssh/internal/edition"
	"ryo-ssh/internal/sshmgr"
	"ryo-ssh/internal/store"
	"github.com/gorilla/websocket"
)

var wsUpgrader = websocket.Upgrader{
	ReadBufferSize:  16 * 1024,
	WriteBufferSize: 16 * 1024,
	CheckOrigin: func(r *http.Request) bool {
		return true
	},
}

func (s *Server) handleListSessions(w http.ResponseWriter, r *http.Request, id auth.Identity) {
	writeJSON(w, http.StatusOK, map[string]any{"sessions": s.sessions.List(id.UserID)})
}

func (s *Server) handleOpenSession(w http.ResponseWriter, r *http.Request, id auth.Identity) {
	var req struct {
		HostID        string     `json:"hostId"`
		RuntimeSecret string     `json:"runtimeSecret"`
		Cols          int        `json:"cols"`
		Rows          int        `json:"rows"`
		QuickHost     *store.Host `json:"quickHost"`
		SaveHost      bool       `json:"saveHost"`
	}
	if err := decodeJSON(r, &req); err != nil {
		writeError(w, http.StatusBadRequest, "invalid request body")
		return
	}

	var resolved *store.ResolvedAuth
	var err error
	runtimeSecret := req.RuntimeSecret

	if edition.StoreRestricted {
		if req.QuickHost != nil {
			if req.QuickHost.PrivateKey != "" || req.QuickHost.Passphrase != "" || req.QuickHost.AuthType == store.AuthPrivateKey {
				writeError(w, http.StatusForbidden, "SSH private key authentication is disabled in fnOS App Center edition")
				return
			}
			if runtimeSecret == "" {
				runtimeSecret = req.QuickHost.Password
			}
			req.QuickHost.Password = ""
			req.QuickHost.PrivateKey = ""
			req.QuickHost.Passphrase = ""
			req.QuickHost.CredentialID = ""
			req.QuickHost.JumpHostID = ""
			req.QuickHost.AuthType = store.AuthInteractive
		}
		if runtimeSecret == "" {
			writeError(w, http.StatusBadRequest, "SSH password is required for each connection")
			return
		}
	}

	if req.HostID != "" {
		resolved, err = s.store.ResolveHostAuth(id.UserID, req.HostID)
		if err != nil {
			writeStoreErr(w, err)
			return
		}
	} else if req.QuickHost != nil {
		h := *req.QuickHost
		if h.Port <= 0 || h.Port > 65535 {
			h.Port = 22
		}
		if h.Name == "" {
			h.Name = h.Host
		}
		if req.SaveHost {
			saved, saveErr := s.store.UpsertHost(id.UserID, h, false)
			if saveErr != nil {
				writeStoreErr(w, saveErr)
				return
			}
			resolved, err = s.store.ResolveHostAuth(id.UserID, saved.ID)
			if err != nil {
				writeStoreErr(w, err)
				return
			}
		} else {
			resolved = &store.ResolvedAuth{
				Host:       h,
				Username:   h.Username,
				AuthType:   h.AuthType,
				Password:   h.Password,
				PrivateKey: h.PrivateKey,
				Passphrase: h.Passphrase,
			}
			if h.JumpHostID != "" {
				jump, jerr := s.store.ResolveHostAuth(id.UserID, h.JumpHostID)
				if jerr != nil {
					writeStoreErr(w, jerr)
					return
				}
				resolved.JumpChain = append(jump.JumpChain, jump)
			}
		}
	} else {
		writeError(w, http.StatusBadRequest, "hostId or quickHost is required")
		return
	}

	ctx, cancel := context.WithTimeout(r.Context(), 20*time.Second)
	defer cancel()

	sess, err := s.sessions.OpenSession(ctx, s.store, id.UserID, resolved, runtimeSecret, req.Cols, req.Rows)
	if err != nil {
		writeError(w, http.StatusBadGateway, "SSH 连接失败: "+err.Error())
		return
	}
	writeJSON(w, http.StatusCreated, sess.Info())
}

func (s *Server) handleCloseSession(w http.ResponseWriter, r *http.Request, id auth.Identity) {
	if err := s.sessions.Close(id.UserID, r.PathValue("id")); err != nil {
		if errors.Is(err, sshmgr.ErrSessionNotFound) {
			writeError(w, http.StatusNotFound, "会话不存在或已关闭")
			return
		}
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"ok": true})
}

func (s *Server) handleBroadcast(w http.ResponseWriter, r *http.Request, id auth.Identity) {
	var req struct {
		SessionIDs []string `json:"sessionIds"`
		Data       string   `json:"data"`
	}
	if err := decodeJSON(r, &req); err != nil {
		writeError(w, http.StatusBadRequest, "invalid request body")
		return
	}
	errs := s.sessions.BroadcastInput(id.UserID, req.SessionIDs, []byte(req.Data))
	writeJSON(w, http.StatusOK, map[string]any{"ok": len(errs) == 0, "errors": errs})
}

func (s *Server) handleSessionMetrics(w http.ResponseWriter, r *http.Request, id auth.Identity) {
	sess, err := s.sessions.Get(id.UserID, r.PathValue("id"))
	if err != nil {
		writeError(w, http.StatusNotFound, "会话不存在")
		return
	}
	m, err := sess.CollectMetrics()
	if err != nil {
		writeError(w, http.StatusBadGateway, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, m)
}

type wsClientMsg struct {
	Type string `json:"type"`
	Data string `json:"data,omitempty"`
	Cols int    `json:"cols,omitempty"`
	Rows int    `json:"rows,omitempty"`
}

func (s *Server) handleTerminalWS(w http.ResponseWriter, r *http.Request, id auth.Identity) {
	sess, err := s.sessions.Get(id.UserID, r.PathValue("id"))
	if err != nil {
		writeError(w, http.StatusNotFound, "会话不存在")
		return
	}

	conn, err := wsUpgrader.Upgrade(w, r, nil)
	if err != nil {
		return
	}
	defer conn.Close()

	snapshot, sub, subErr := sess.Subscribe()
	if len(snapshot) > 0 {
		_ = conn.WriteMessage(websocket.BinaryMessage, snapshot)
	}
	if errors.Is(subErr, io.EOF) {
		_ = conn.WriteJSON(map[string]any{"type": "status", "status": "closed"})
		return
	}
	defer sess.Unsubscribe(sub)

	done := make(chan struct{})
	go func() {
		defer close(done)
		pingTicker := time.NewTicker(25 * time.Second)
		defer pingTicker.Stop()
		for {
			select {
			case chunk, ok := <-sub.Chunks():
				if !ok {
					_ = conn.WriteJSON(map[string]any{"type": "status", "status": "closed"})
					return
				}
				if err := conn.WriteMessage(websocket.BinaryMessage, chunk); err != nil {
					return
				}
			case <-pingTicker.C:
				if err := conn.WriteControl(websocket.PingMessage, []byte("ka"), time.Now().Add(5*time.Second)); err != nil {
					return
				}
			}
		}
	}()

	_ = conn.SetReadDeadline(time.Now().Add(90 * time.Second))
	conn.SetPongHandler(func(string) error {
		return conn.SetReadDeadline(time.Now().Add(90 * time.Second))
	})

	for {
		msgType, payload, err := conn.ReadMessage()
		if err != nil {
			break
		}
		_ = conn.SetReadDeadline(time.Now().Add(90 * time.Second))

		if msgType == websocket.BinaryMessage {
			_ = sess.Write(payload)
			continue
		}
		var msg wsClientMsg
		if json.Unmarshal(payload, &msg) == nil && msg.Type != "" {
			switch msg.Type {
			case "input":
				_ = sess.Write([]byte(msg.Data))
			case "resize":
				_ = sess.Resize(msg.Cols, msg.Rows)
			case "ping":
				_ = conn.WriteJSON(map[string]any{"type": "pong"})
			}
			continue
		}
		_ = sess.Write(payload)
	}

	<-done
}
