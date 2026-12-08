package web

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"net/url"
	"strings"

	modelidentity "github.com/zuzuka28/logseq-selfhost/gateway/internal/model/identity"
	modelsession "github.com/zuzuka28/logseq-selfhost/gateway/internal/model/session"
)

// ServeHTTP rejects host confusion, cross-origin requests and untrusted sync credentials.
func (h *Handler) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	setHeaders(w)

	if !h.acceptRequest(w, r) {
		return
	}

	if strings.HasPrefix(r.URL.Path, "/selfhost/plugin-assets/") {
		h.servePluginAsset(w, r)
		return
	}

	metadata, err := h.authorizeRequest(r)
	if err != nil {
		h.denyRequest(w, r, err)
		return
	}

	if strings.HasPrefix(r.URL.Path, "/selfhost/profile/") {
		r.Body = http.MaxBytesReader(w, r.Body, 1024*1024+1)
	}

	r = r.WithContext(context.WithValue(r.Context(), requestKey{}, metadata))
	h.dispatchRequest(w, r, metadata.ID)
}

func (h *Handler) acceptRequest(w http.ResponseWriter, r *http.Request) bool {
	if r.Method == http.MethodGet && r.URL.Path == "/healthz" {
		w.WriteHeader(http.StatusOK)
		return false
	}

	if r.Method == http.MethodGet && r.URL.Path == "/selfhost/jwks" {
		if h.opts.Portal {
			http.NotFound(w, r)
		} else {
			h.control.ServeHTTP(w, r)
		}

		return false
	}

	if r.Host != h.host {
		http.Error(w, "Wrong tenant host", http.StatusMisdirectedRequest)
		return false
	}

	if !isCanonicalPath(r.URL) {
		http.Error(w, "Invalid path", http.StatusBadRequest)
		return false
	}

	if isPluginAssetRead(r) {
		return true
	}

	if !h.isAllowedOrigin(r) {
		http.Error(w, "Origin denied", http.StatusForbidden)
		return false
	}

	return true
}

func (h *Handler) authorizeRequest(r *http.Request) (requestContext, error) {
	metadata := requestContext{
		ID:         cookieValue(r, sessionCookie),
		PendingID:  cookieValue(r, loginCookie),
		Session:    nil,
		AssetQuery: "",
	}
	if isPublicControl(r.URL.Path) {
		return metadata, nil
	}

	current, err := h.session.Fetch(r.Context(), modelsession.FetchServiceQuery{ID: metadata.ID})
	if err != nil {
		return metadata, fmt.Errorf("authorize browser session: %w", err)
	}

	metadata.Session = current

	return metadata, nil
}

func (h *Handler) dispatchRequest(w http.ResponseWriter, r *http.Request, id string) {
	if h.opts.Portal {
		h.dispatchPortal(w, r)
		return
	}

	if strings.HasPrefix(r.URL.Path, "/selfhost/") {
		h.control.ServeHTTP(w, r)
		return
	}

	if isSyncPath(r.URL.Path) {
		h.syncProxy.ServeHTTP(h.trackUpgrade(w, r, id), r)
		return
	}

	if isBlockedPath(r.URL.Path) {
		http.NotFound(w, r)
		return
	}

	h.webProxy.ServeHTTP(w, r)
}

func (h *Handler) dispatchPortal(w http.ResponseWriter, r *http.Request) {
	if r.URL.Path == "/" || r.URL.Path == "/selfhost/account" {
		http.Redirect(w, r, "/selfhost/spaces", http.StatusFound)
		return
	}

	switch r.URL.Path {
	case "/selfhost/login", "/selfhost/callback", "/selfhost/logout", "/selfhost/spaces":
		h.control.ServeHTTP(w, r)

	default:
		http.NotFound(w, r)
	}
}

func setHeaders(w http.ResponseWriter) {
	w.Header().Set("Cache-Control", "no-store")
	w.Header().Set("X-Content-Type-Options", "nosniff")
	w.Header().Set("Referrer-Policy", "same-origin")
	w.Header().Set("X-Frame-Options", "DENY")
}

func (h *Handler) isAllowedOrigin(r *http.Request) bool {
	origin := r.Header.Get("Origin")
	if origin != "" && origin != h.opts.PublicURL {
		return false
	}

	if r.Method != http.MethodGet && r.Method != http.MethodHead && origin != h.opts.PublicURL {
		return false
	}

	return !strings.EqualFold(r.Header.Get("Upgrade"), "websocket") || origin == h.opts.PublicURL
}

func isPublicControl(path string) bool {
	return path == "/selfhost/login" || path == "/selfhost/callback" || path == "/selfhost/logout"
}

func isCanonicalPath(u *url.URL) bool {
	path := strings.ToLower(u.EscapedPath())
	if strings.HasPrefix(path, "//") || strings.ContainsAny(u.Path, "\\\r\n\x00") {
		return false
	}

	for _, encoded := range []string{"%2f", "%5c", "%2e", "%00", "%0a", "%0d"} {
		if strings.Contains(path, encoded) {
			return false
		}
	}

	for part := range strings.SplitSeq(u.Path, "/") {
		if part == "." || part == ".." {
			return false
		}
	}

	return true
}

func isSyncPath(path string) bool {
	for _, prefix := range []string{"/graphs", "/sync", "/assets", "/e2ee"} {
		if path == prefix || strings.HasPrefix(path, prefix+"/") {
			return true
		}
	}

	return false
}

func isBlockedPath(path string) bool {
	for _, prefix := range []string{
		"/api", "/admin", "/mcp", "/openapi.json", "/file-sync", "/personal-access-tokens",
	} {
		if path == prefix || strings.HasPrefix(path, prefix+"/") {
			return true
		}
	}

	return false
}

func (h *Handler) denyRequest(w http.ResponseWriter, r *http.Request, err error) {
	if !errors.Is(err, modelsession.ErrNotFound) && !errors.Is(err, modelidentity.ErrDenied) {
		h.logger.WarnContext(r.Context(), "session authorization unavailable")
	}

	if isSyncPath(r.URL.Path) || strings.HasPrefix(r.URL.Path, "/selfhost/") ||
		strings.EqualFold(r.Header.Get("Upgrade"), "websocket") {
		http.Error(w, "Login required", http.StatusUnauthorized)
		return
	}

	http.Redirect(w, r, "/selfhost/login", http.StatusFound)
}

func cookieValue(r *http.Request, name string) string {
	cookie, err := r.Cookie(name)
	if err != nil {
		return ""
	}

	return cookie.Value
}

func isPluginAssetRead(r *http.Request) bool {
	return r.Method == http.MethodGet && strings.HasPrefix(r.URL.Path, "/selfhost/plugin-assets/")
}
