// Package web exposes the tenant gateway's HTTP control and proxy surface.
package web

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"net"
	"net/http"
	"net/http/httputil"
	"net/url"
	"sync"

	"github.com/zuzuka28/logseq-selfhost/gateway/internal/handler/rest/web/gen"
	modelidentity "github.com/zuzuka28/logseq-selfhost/gateway/internal/model/identity"
	modelasset "github.com/zuzuka28/logseq-selfhost/gateway/internal/model/pluginasset"
	modelprofile "github.com/zuzuka28/logseq-selfhost/gateway/internal/model/profile"
	modelsession "github.com/zuzuka28/logseq-selfhost/gateway/internal/model/session"
)

type (
	// Opts defines the transport addresses for one tenant.
	Opts struct {
		PublicURL string
		TenantID  string
		WebURL    string
		SyncURL   string
		PortalURL string
		Portal    bool
	}
	// Handler authenticates both HTTP and upgraded WebSocket requests.
	Handler struct {
		session     SessionService
		token       TokenRepository
		space       SpaceService
		profile     ProfileService
		asset       AssetService
		opts        Opts
		host        string
		webProxy    *httputil.ReverseProxy
		syncProxy   *httputil.ReverseProxy
		control     http.Handler
		logger      *slog.Logger
		mutex       sync.Mutex
		connections map[string]map[net.Conn]struct{}
	}
	requestKey     struct{}
	requestContext struct {
		ID         string
		PendingID  string
		Session    *modelsession.Session
		AssetQuery string
	}
)

// NewHandler assembles generated control routes and streaming backend proxies.
func NewHandler(
	opts Opts,
	dependencies Dependencies,
	logger *slog.Logger,
) (*Handler, error) {
	origin, err := url.Parse(opts.PublicURL)
	if err != nil {
		return nil, fmt.Errorf("parse public origin: %w", err)
	}

	h := &Handler{
		webProxy:    nil,
		syncProxy:   nil,
		control:     nil,
		mutex:       sync.Mutex{},
		session:     dependencies.Session,
		token:       dependencies.Token,
		space:       dependencies.Space,
		profile:     dependencies.Profile,
		asset:       dependencies.Asset,
		opts:        opts,
		host:        origin.Host,
		logger:      logger,
		connections: make(map[string]map[net.Conn]struct{}),
	}

	if !opts.Portal {
		h.webProxy, err = h.newProxy(opts.WebURL, false)
		if err != nil {
			return nil, fmt.Errorf("prepare web proxy: %w", err)
		}

		h.syncProxy, err = h.newProxy(opts.SyncURL, true)
		if err != nil {
			return nil, fmt.Errorf("prepare sync proxy: %w", err)
		}
	}

	h.control = gen.Handler(gen.NewStrictHandlerWithOptions(h, nil, gen.StrictHTTPServerOptions{
		RequestErrorHandlerFunc: func(w http.ResponseWriter, _ *http.Request, _ error) {
			http.Error(w, "Invalid request", http.StatusBadRequest)
		},
		ResponseErrorHandlerFunc: func(w http.ResponseWriter, r *http.Request, err error) {
			if errors.Is(err, modelprofile.ErrInvalid) || errors.Is(err, modelasset.ErrInvalid) {
				http.Error(w, "Invalid profile document", http.StatusBadRequest)
				return
			}

			if errors.Is(err, modelidentity.ErrDenied) {
				http.Error(w, "Access denied", http.StatusForbidden)
				return
			}

			h.logger.WarnContext(r.Context(), "authentication unavailable")
			http.Error(w, "Authentication unavailable", http.StatusBadGateway)
		},
	}))

	return h, nil
}

func requestFrom(ctx context.Context) requestContext {
	request, _ := ctx.Value(requestKey{}).(requestContext)
	return request
}
