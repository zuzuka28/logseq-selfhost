package web

import (
	"net/http"
	"net/url"
	"strings"
)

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
