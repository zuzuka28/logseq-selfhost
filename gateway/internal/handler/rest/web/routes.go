package web

import (
	"fmt"
	"net/http"
	"regexp"

	"github.com/zuzuka28/logseq-selfhost/gateway/internal/handler/rest/web/gen"
	"github.com/zuzuka28/logseq-selfhost/gateway/internal/handler/rest/web/graph"
	"github.com/zuzuka28/logseq-selfhost/gateway/internal/handler/rest/web/session"
	"github.com/zuzuka28/logseq-selfhost/gateway/internal/handler/rest/web/upstream"
)

type route struct {
	method  string
	pattern *regexp.Regexp
	handler http.Handler
}

type routeTable []route

func (h *Handler) prepareRoutes(token session.TokenRepository) (http.Handler, error) {
	control := h.controlHandler()

	graphs, err := graph.NewHandler(
		upstream.Opts{URL: h.opts.SyncURL, PublicHost: h.host}, token, h.logger,
	)
	if err != nil {
		return nil, fmt.Errorf("prepare graph handler: %w", err)
	}

	frontend, err := upstream.NewHandler(upstream.Opts{URL: h.opts.WebURL, PublicHost: h.host}, nil, h.logger)
	if err != nil {
		return nil, fmt.Errorf("prepare frontend proxy: %w", err)
	}

	return h.tenantRoutes(control, graphs, frontend), nil
}

func (h *Handler) controlHandler() http.Handler {
	return gen.Handler(gen.NewStrictHandlerWithOptions(h, nil, gen.StrictHTTPServerOptions{
		RequestErrorHandlerFunc:  invalidRequest,
		ResponseErrorHandlerFunc: h.respondControlError,
	}))
}

func (h *Handler) tenantRoutes(control, graphs, frontend http.Handler) routeTable {
	return routeTable{
		newRoute(http.MethodGet, `^/healthz$`, http.HandlerFunc(health)),
		newRoute(http.MethodGet, `^/selfhost/jwks$`, control),
		newRoute("", `^/selfhost/plugin-assets/`, h.public(h.PluginAssetHandler)),
		newRoute("", `^/selfhost/(login|callback|logout)$`, h.public(control)),
		newRoute("", `^/selfhost/profile-sync/`, h.private(withBodyLimit(h.withTrackedUpgrade(control)))),
		newRoute("", `^/selfhost/`, h.private(h.withTrackedUpgrade(control))),
		newRoute("", `^/(graphs|sync|assets|e2ee)(/|$)`, h.private(h.withTrackedUpgrade(graphs))),
		newRoute("", `^/(api|admin|mcp|openapi\.json|file-sync|personal-access-tokens)(/|$)`,
			h.private(http.NotFoundHandler())),
		newRoute("", `.*`, h.private(frontend)),
	}
}

func newRoute(method, pattern string, handler http.Handler) route {
	return route{method: method, pattern: regexp.MustCompile(pattern), handler: handler}
}

// ServeHTTP dispatches the first matching route, continuing past unrelated entries.
func (routes routeTable) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	for _, route := range routes {
		if route.method != "" && route.method != r.Method {
			continue
		}

		if !route.pattern.MatchString(r.URL.Path) {
			continue
		}

		route.handler.ServeHTTP(w, r)

		return
	}

	http.NotFound(w, r)
}

func health(w http.ResponseWriter, _ *http.Request) {
	w.WriteHeader(http.StatusOK)
}
