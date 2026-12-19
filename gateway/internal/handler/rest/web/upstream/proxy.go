package upstream

import (
	"log/slog"
	"net/http"
	"net/http/httputil"
	"net/url"
	"strings"
	"time"
)

func prepareProxy(host string, backend *url.URL, logger *slog.Logger) *httputil.ReverseProxy {
	return &httputil.ReverseProxy{ //nolint:exhaustruct // Optional callbacks use standard proxy defaults.
		Rewrite: func(request *httputil.ProxyRequest) {
			rewriteRequest(request, host, backend)
		},
		Transport: &http.Transport{ //nolint:exhaustruct // Loopback HTTP needs no proxy or TLS hooks.
			ResponseHeaderTimeout: 30 * time.Second,
			IdleConnTimeout:       90 * time.Second,
		},
		ModifyResponse: sanitizeResponse,
		ErrorHandler: func(w http.ResponseWriter, r *http.Request, _ error) {
			logger.WarnContext(r.Context(), "backend unavailable")
			http.Error(w, "Backend unavailable", http.StatusBadGateway)
		},
	}
}

func rewriteRequest(request *httputil.ProxyRequest, host string, backend *url.URL) {
	request.SetURL(backend)
	request.Out.Host = host
	cleanHeaders(request.Out.Header)
	request.Out.Header.Set("X-Forwarded-Proto", "https")

	query := request.Out.URL.Query()
	query.Del("token")

	request.Out.URL.RawQuery = query.Encode()

	token, _ := request.In.Context().Value(credentialKey{}).(string)
	if token != "" {
		request.Out.Header.Set("Authorization", "Bearer "+token)
	}
}

func cleanHeaders(header http.Header) {
	for key := range header {
		lower := strings.ToLower(key)
		if lower == "cookie" || lower == "authorization" || lower == "proxy-authorization" ||
			lower == "x-db-sync-admin-token" || lower == "forwarded" ||
			strings.HasPrefix(lower, "x-auth") || strings.HasPrefix(lower, "x-forwarded-") ||
			strings.HasPrefix(lower, "x-remote-") {
			header.Del(key)
		}
	}
}

func sanitizeResponse(response *http.Response) error {
	for key := range response.Header {
		if strings.HasPrefix(strings.ToLower(key), "access-control-") ||
			strings.EqualFold(key, "Set-Cookie") {
			response.Header.Del(key)
		}
	}

	response.Header.Set("Cache-Control", "no-store")

	return nil
}
