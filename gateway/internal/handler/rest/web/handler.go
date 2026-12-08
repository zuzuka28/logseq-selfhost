// Package web assembles the tenant gateway's HTTP routes and middleware.
package web

import (
	"fmt"
	"log/slog"
	"net"
	"net/http"
	"net/url"
	"sync"

	"github.com/zuzuka28/logseq-selfhost/gateway/internal/handler/rest/web/gen"
	"github.com/zuzuka28/logseq-selfhost/gateway/internal/handler/rest/web/pluginasset"
	"github.com/zuzuka28/logseq-selfhost/gateway/internal/handler/rest/web/profile"
	"github.com/zuzuka28/logseq-selfhost/gateway/internal/handler/rest/web/session"
)

type (
	// Opts defines the transport addresses for one tenant.
	Opts struct {
		PublicURL string
		TenantID  string
		WebURL    string
		SyncURL   string
	}
	// Handler composes entity controllers and protects HTTP and WebSocket requests.
	Handler struct {
		SessionHandler
		ProfileHandler
		PluginAssetHandler

		session     SessionService
		http        http.Handler
		opts        Opts
		host        string
		logger      *slog.Logger
		mutex       sync.Mutex
		connections map[string]map[net.Conn]struct{}
	}
)

var _ gen.StrictServerInterface = (*Handler)(nil)

// NewHandler assembles entity controllers, routes and request middleware.
func NewHandler(opts Opts, dependencies Dependencies, logger *slog.Logger) (*Handler, error) {
	origin, err := url.Parse(opts.PublicURL)
	if err != nil {
		return nil, fmt.Errorf("parse public origin: %w", err)
	}

	h := prepareHandler(opts, origin.Host, dependencies.Session, logger)
	h.mountControllers(dependencies)

	routes, err := h.prepareRoutes(dependencies.Token)
	if err != nil {
		return nil, fmt.Errorf("prepare gateway routes: %w", err)
	}

	h.http = withHeaders(routes)

	return h, nil
}

func prepareHandler(opts Opts, host string, service SessionService, logger *slog.Logger) *Handler {
	return &Handler{
		SessionHandler: nil, ProfileHandler: nil, PluginAssetHandler: nil,
		session: service, http: nil, opts: opts, host: host, logger: logger,
		mutex: sync.Mutex{}, connections: make(map[string]map[net.Conn]struct{}),
	}
}

func (h *Handler) mountControllers(dependencies Dependencies) {
	h.SessionHandler = session.NewHandler(
		session.Opts{TenantID: h.opts.TenantID},
		session.Dependencies{
			Session: dependencies.Session, Token: dependencies.Token,
			Profile: dependencies.Profile, Connections: h,
		},
	)
	h.ProfileHandler = profile.NewHandler(dependencies.Profile)
	h.PluginAssetHandler = pluginasset.NewHandler(dependencies.Asset, h.logger)
}
