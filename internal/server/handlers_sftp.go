package server

import (
	"fmt"
	"io"
	"net/http"
	"path"
	"strconv"

	"ryo-ssh/internal/auth"
)

func (s *Server) handleSFTPList(w http.ResponseWriter, r *http.Request, id auth.Identity) {
	sess, err := s.sessions.Get(id.UserID, r.PathValue("id"))
	if err != nil {
		writeError(w, http.StatusNotFound, "会话不存在")
		return
	}
	dir := r.URL.Query().Get("path")
	resolvedDir, entries, err := sess.SFTPList(dir)
	if err != nil {
		writeError(w, http.StatusBadGateway, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{
		"path":    resolvedDir,
		"entries": entries,
	})
}

func (s *Server) handleSFTPMkdir(w http.ResponseWriter, r *http.Request, id auth.Identity) {
	sess, err := s.sessions.Get(id.UserID, r.PathValue("id"))
	if err != nil {
		writeError(w, http.StatusNotFound, "会话不存在")
		return
	}
	var req struct {
		Path string `json:"path"`
	}
	if err := decodeJSON(r, &req); err != nil || req.Path == "" {
		writeError(w, http.StatusBadRequest, "path is required")
		return
	}
	if err := sess.SFTPMkdir(req.Path); err != nil {
		writeError(w, http.StatusBadGateway, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"ok": true})
}

func (s *Server) handleSFTPRename(w http.ResponseWriter, r *http.Request, id auth.Identity) {
	sess, err := s.sessions.Get(id.UserID, r.PathValue("id"))
	if err != nil {
		writeError(w, http.StatusNotFound, "会话不存在")
		return
	}
	var req struct {
		OldPath string `json:"oldPath"`
		NewPath string `json:"newPath"`
	}
	if err := decodeJSON(r, &req); err != nil || req.OldPath == "" || req.NewPath == "" {
		writeError(w, http.StatusBadRequest, "oldPath and newPath are required")
		return
	}
	if err := sess.SFTPRename(req.OldPath, req.NewPath); err != nil {
		writeError(w, http.StatusBadGateway, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"ok": true})
}

func (s *Server) handleSFTPChmod(w http.ResponseWriter, r *http.Request, id auth.Identity) {
	sess, err := s.sessions.Get(id.UserID, r.PathValue("id"))
	if err != nil {
		writeError(w, http.StatusNotFound, "会话不存在")
		return
	}
	var req struct {
		Path string `json:"path"`
		Mode string `json:"mode"`
	}
	if err := decodeJSON(r, &req); err != nil || req.Path == "" || req.Mode == "" {
		writeError(w, http.StatusBadRequest, "path and mode are required")
		return
	}
	parsed, err := strconv.ParseUint(req.Mode, 8, 32)
	if err != nil {
		writeError(w, http.StatusBadRequest, "invalid octal mode")
		return
	}
	if err := sess.SFTPChmod(req.Path, uint32(parsed)); err != nil {
		writeError(w, http.StatusBadGateway, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"ok": true})
}

func (s *Server) handleSFTPRemove(w http.ResponseWriter, r *http.Request, id auth.Identity) {
	sess, err := s.sessions.Get(id.UserID, r.PathValue("id"))
	if err != nil {
		writeError(w, http.StatusNotFound, "会话不存在")
		return
	}
	var req struct {
		Path      string `json:"path"`
		Recursive bool   `json:"recursive"`
	}
	if err := decodeJSON(r, &req); err != nil || req.Path == "" {
		writeError(w, http.StatusBadRequest, "path is required")
		return
	}
	if err := sess.SFTPRemove(req.Path, req.Recursive); err != nil {
		writeError(w, http.StatusBadGateway, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"ok": true})
}

func (s *Server) handleSFTPReadFile(w http.ResponseWriter, r *http.Request, id auth.Identity) {
	sess, err := s.sessions.Get(id.UserID, r.PathValue("id"))
	if err != nil {
		writeError(w, http.StatusNotFound, "会话不存在")
		return
	}
	p := r.URL.Query().Get("path")
	if p == "" {
		writeError(w, http.StatusBadRequest, "path is required")
		return
	}
	content, size, err := sess.SFTPReadText(p, 2*1024*1024)
	if err != nil {
		writeError(w, http.StatusBadGateway, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{
		"path":    p,
		"size":    size,
		"content": content,
	})
}

func (s *Server) handleSFTPWriteFile(w http.ResponseWriter, r *http.Request, id auth.Identity) {
	sess, err := s.sessions.Get(id.UserID, r.PathValue("id"))
	if err != nil {
		writeError(w, http.StatusNotFound, "会话不存在")
		return
	}
	var req struct {
		Path    string `json:"path"`
		Content string `json:"content"`
	}
	if err := decodeJSON(r, &req); err != nil || req.Path == "" {
		writeError(w, http.StatusBadRequest, "path is required")
		return
	}
	if err := sess.SFTPWriteText(req.Path, req.Content); err != nil {
		writeError(w, http.StatusBadGateway, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"ok": true})
}

func (s *Server) handleSFTPDownload(w http.ResponseWriter, r *http.Request, id auth.Identity) {
	sess, err := s.sessions.Get(id.UserID, r.PathValue("id"))
	if err != nil {
		writeError(w, http.StatusNotFound, "会话不存在")
		return
	}
	p := r.URL.Query().Get("path")
	if p == "" {
		writeError(w, http.StatusBadRequest, "path is required")
		return
	}
	f, info, err := sess.SFTPOpenDownload(p)
	if err != nil {
		writeError(w, http.StatusBadGateway, err.Error())
		return
	}
	defer f.Close()

	filename := path.Base(p)
	w.Header().Set("Content-Type", "application/octet-stream")
	w.Header().Set("Content-Disposition", fmt.Sprintf(`attachment; filename=%q`, filename))
	w.Header().Set("Content-Length", strconv.FormatInt(info.Size(), 10))
	_, _ = io.Copy(w, f)
}

func (s *Server) handleSFTPUpload(w http.ResponseWriter, r *http.Request, id auth.Identity) {
	sess, err := s.sessions.Get(id.UserID, r.PathValue("id"))
	if err != nil {
		writeError(w, http.StatusNotFound, "会话不存在")
		return
	}
	mr, err := r.MultipartReader()
	if err != nil {
		writeError(w, http.StatusBadRequest, "invalid multipart form")
		return
	}
	targetDir := r.URL.Query().Get("dir")
	if targetDir == "" {
		targetDir = "."
	}

	var uploaded []map[string]any
	for {
		part, err := mr.NextPart()
		if err == io.EOF {
			break
		}
		if err != nil {
			writeError(w, http.StatusBadRequest, err.Error())
			return
		}
		if part.FormName() == "dir" {
			b, _ := io.ReadAll(io.LimitReader(part, 4096))
			if len(b) > 0 {
				targetDir = string(b)
			}
			_ = part.Close()
			continue
		}
		if part.FileName() == "" {
			_ = part.Close()
			continue
		}
		remotePath := path.Join(targetDir, path.Base(part.FileName()))
		n, uerr := sess.SFTPUpload(remotePath, part)
		_ = part.Close()
		if uerr != nil {
			writeError(w, http.StatusBadGateway, uerr.Error())
			return
		}
		uploaded = append(uploaded, map[string]any{
			"name": path.Base(part.FileName()),
			"path": remotePath,
			"size": n,
		})
	}
	writeJSON(w, http.StatusOK, map[string]any{"uploaded": uploaded})
}
