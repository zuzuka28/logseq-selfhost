package web

import (
	"fmt"
	"net/http"
	"net/http/httputil"
	"net/url"
	"strings"
	"time"

	modelsession "github.com/zuzuka28/logseq-selfhost/gateway/internal/model/session"
)

func (h *Handler) newProxy(target string, syncBackend bool) (*httputil.ReverseProxy, error) {
	backend, err := url.Parse(target)
	if err != nil {
		return nil, fmt.Errorf("parse backend URL: %w", err)
	}

	proxy := &httputil.ReverseProxy{ //nolint:exhaustruct // Optional callbacks use standard proxy defaults.
		Rewrite: func(request *httputil.ProxyRequest) {
			request.SetURL(backend)
			request.Out.Host = h.host
			cleanProxyHeaders(request.Out.Header)
			request.Out.Header.Set("X-Forwarded-Proto", "https")
			query := request.Out.URL.Query()
			query.Del("token")

			request.Out.URL.RawQuery = query.Encode()
			if syncBackend {
				current := requestFrom(request.In.Context()).Session

				token, signErr := h.token.Sign(
					request.In.Context(),
					modelsession.SignRepositoryQuery{Session: *current},
				)
				if signErr == nil {
					request.Out.Header.Set("Authorization", "Bearer "+token)
				}
			}
		},
		Transport: &http.Transport{ //nolint:exhaustruct // Loopback HTTP needs no proxy or TLS hooks.
			ResponseHeaderTimeout: 30 * time.Second,
			IdleConnTimeout:       90 * time.Second,
		},
		ModifyResponse: func(response *http.Response) error {
			for key := range response.Header {
				if strings.HasPrefix(strings.ToLower(key), "access-control-") ||
					strings.EqualFold(key, "Set-Cookie") {
					response.Header.Del(key)
				}
			}

			response.Header.Set("Cache-Control", "no-store")

			return nil
		},
		ErrorHandler: func(w http.ResponseWriter, r *http.Request, _ error) {
			h.logger.WarnContext(r.Context(), "backend unavailable")
			http.Error(w, "Backend unavailable", http.StatusBadGateway)
		},
	}

	return proxy, nil
}

func cleanProxyHeaders(header http.Header) {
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
