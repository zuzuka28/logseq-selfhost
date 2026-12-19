// Package upstream forwards sanitized tenant requests to a configured backend.
package upstream

import (
	"context"
	"fmt"
	"log/slog"
	"net/http"
	"net/http/httputil"
	"net/url"
)

// Opts defines the backend destination and tenant host.
type Opts struct {
	URL        string
	PublicHost string
}

// Authorize supplies a short-lived backend credential for each request.
type Authorize func(context.Context) (string, error)

// Handler sanitizes browser credentials before forwarding requests upstream.
type Handler struct {
	proxy     *httputil.ReverseProxy
	authorize Authorize
	logger    *slog.Logger
}

type credentialKey struct{}

// NewHandler prepares a backend proxy with optional per-request authorization.
func NewHandler(opts Opts, authorize Authorize, logger *slog.Logger) (*Handler, error) {
	backend, err := url.Parse(opts.URL)
	if err != nil {
		return nil, fmt.Errorf("parse backend URL: %w", err)
	}

	return &Handler{
		proxy: prepareProxy(opts.PublicHost, backend, logger), authorize: authorize, logger: logger,
	}, nil
}

// ServeHTTP authorizes the backend request before forwarding it.
func (h *Handler) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	token, err := h.credentials(r.Context())
	if err != nil {
		h.logger.WarnContext(r.Context(), "backend authorization unavailable")
		http.Error(w, "Backend unavailable", http.StatusBadGateway)

		return
	}

	ctx := context.WithValue(r.Context(), credentialKey{}, token)
	h.proxy.ServeHTTP(w, r.WithContext(ctx))
}

func (h *Handler) credentials(ctx context.Context) (string, error) {
	if h.authorize == nil {
		return "", nil
	}

	token, err := h.authorize(ctx)
	if err != nil {
		return "", fmt.Errorf("authorize backend request: %w", err)
	}

	return token, nil
}
