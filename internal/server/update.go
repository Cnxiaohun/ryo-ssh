package server

import (
	"context"
	"encoding/json"
	"net/http"
	"strconv"
	"strings"
	"sync"
	"time"

	"ryo-ssh/internal/auth"
)

const (
	githubLatestReleaseAPI = "https://api.github.com/repos/Cnxiaohun/ryo-ssh/releases/latest"
	githubReleasesPageURL  = "https://github.com/Cnxiaohun/ryo-ssh/releases"
	updateCheckCacheTTL    = 15 * time.Minute
)

type updateCheckResult struct {
	Current   string `json:"current"`
	Latest    string `json:"latest,omitempty"`
	HasUpdate bool   `json:"hasUpdate"`
	URL       string `json:"url"`
	Offline   bool   `json:"offline,omitempty"`
}

type updateChecker struct {
	endpoint string
	client   *http.Client

	mu        sync.Mutex
	cachedAt  time.Time
	cachedRes *updateCheckResult
}

func newUpdateChecker() *updateChecker {
	return &updateChecker{
		endpoint: githubLatestReleaseAPI,
		client:   &http.Client{Timeout: 5 * time.Second},
	}
}

func (s *Server) handleCheckUpdate(w http.ResponseWriter, r *http.Request, _ auth.Identity) {
	force := r.URL.Query().Get("force") == "1"
	res := s.checkUpdate(r.Context(), force)
	writeJSON(w, http.StatusOK, res)
}

func (s *Server) checkUpdate(ctx context.Context, force bool) updateCheckResult {
	cur := strings.TrimPrefix(strings.TrimSpace(s.version), "v")
	if s.updater == nil {
		return updateCheckResult{Current: cur, URL: githubReleasesPageURL}
	}

	if !force {
		s.updater.mu.Lock()
		if s.updater.cachedRes != nil && time.Since(s.updater.cachedAt) < updateCheckCacheTTL {
			out := *s.updater.cachedRes
			out.Current = cur
			out.HasUpdate = out.Latest != "" && compareSemver(cur, out.Latest) < 0
			s.updater.mu.Unlock()
			return out
		}
		s.updater.mu.Unlock()
	}

	reqCtx, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()

	req, err := http.NewRequestWithContext(reqCtx, http.MethodGet, s.updater.endpoint, nil)
	if err != nil {
		return updateCheckResult{Current: cur, URL: githubReleasesPageURL, Offline: true}
	}
	req.Header.Set("Accept", "application/vnd.github+json")
	req.Header.Set("User-Agent", "ryo-ssh/"+cur)

	resp, err := s.updater.client.Do(req)
	if err != nil {
		return updateCheckResult{Current: cur, URL: githubReleasesPageURL, Offline: true}
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return updateCheckResult{Current: cur, URL: githubReleasesPageURL, Offline: true}
	}

	var payload struct {
		TagName string `json:"tag_name"`
		HTMLURL string `json:"html_url"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&payload); err != nil {
		return updateCheckResult{Current: cur, URL: githubReleasesPageURL, Offline: true}
	}

	latest := strings.TrimPrefix(strings.TrimSpace(payload.TagName), "v")
	url := strings.TrimSpace(payload.HTMLURL)
	if url == "" {
		url = githubReleasesPageURL
	}

	out := updateCheckResult{
		Current:   cur,
		Latest:    latest,
		HasUpdate: latest != "" && cur != "" && compareSemver(cur, latest) < 0,
		URL:       url,
	}

	s.updater.mu.Lock()
	copyRes := out
	s.updater.cachedRes = &copyRes
	s.updater.cachedAt = time.Now()
	s.updater.mu.Unlock()

	return out
}

// compareSemver returns -1 if a < b, 0 if a == b, 1 if a > b.
func compareSemver(a, b string) int {
	pa := parseSemverParts(a)
	pb := parseSemverParts(b)
	for i := 0; i < 3; i++ {
		if pa[i] < pb[i] {
			return -1
		}
		if pa[i] > pb[i] {
			return 1
		}
	}
	return 0
}

func parseSemverParts(v string) [3]int {
	v = strings.TrimPrefix(strings.TrimSpace(v), "v")
	if idx := strings.IndexAny(v, "-+"); idx >= 0 {
		v = v[:idx]
	}
	parts := strings.Split(v, ".")
	var out [3]int
	for i := 0; i < len(parts) && i < 3; i++ {
		n, err := strconv.Atoi(parts[i])
		if err == nil && n >= 0 {
			out[i] = n
		}
	}
	return out
}
