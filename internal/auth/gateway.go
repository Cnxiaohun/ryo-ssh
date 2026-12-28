package auth

import (
	"net/http"
	"strings"
)

// Identity represents the authenticated fnOS user forwarded by the unified gateway.
type Identity struct {
	UserID   string `json:"userId"`
	Username string `json:"username"`
	IsAdmin  bool   `json:"isAdmin"`
	ViaProxy bool   `json:"viaProxy"`
}

// Extractor resolves caller identity from HTTP requests.
type Extractor struct {
	// AllowLocalDev permits a default local identity when X-Trim-Userid is absent
	// (only enabled when explicitly running in standalone/local dev mode).
	AllowLocalDev bool
	DefaultUserID string
}

// FromRequest extracts the trusted fnOS gateway headers.
func (e Extractor) FromRequest(r *http.Request) (Identity, bool) {
	uid := strings.TrimSpace(r.Header.Get("X-Trim-Userid"))
	if uid == "" {
		if !e.AllowLocalDev {
			return Identity{}, false
		}
		fallback := e.DefaultUserID
		if fallback == "" {
			fallback = "local"
		}
		return Identity{
			UserID:   sanitizeID(fallback),
			Username: "local",
			IsAdmin:  true,
			ViaProxy: false,
		}, true
	}

	username := strings.TrimSpace(r.Header.Get("X-Trim-Username"))
	if username == "" {
		username = "user-" + uid
	}
	isAdminHeader := strings.ToLower(strings.TrimSpace(r.Header.Get("X-Trim-Isadmin")))
	isAdmin := isAdminHeader == "1" || isAdminHeader == "true" || isAdminHeader == "yes"

	return Identity{
		UserID:   sanitizeID(uid),
		Username: username,
		IsAdmin:  isAdmin,
		ViaProxy: true,
	}, true
}

func sanitizeID(s string) string {
	var b strings.Builder
	for _, r := range s {
		if (r >= 'a' && r <= 'z') || (r >= 'A' && r <= 'Z') || (r >= '0' && r <= '9') || r == '-' || r == '_' {
			b.WriteRune(r)
		}
	}
	if b.Len() == 0 {
		return "default"
	}
	return b.String()
}
