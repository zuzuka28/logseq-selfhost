// Package provider builds the gateway dependency graph.
package provider

import (
	"context"
	"encoding/base64"
	"fmt"
	"log/slog"
	"net/http"
	"path/filepath"
	"strings"
	"time"

	"github.com/zuzuka28/logseq-selfhost/gateway/internal/config"
	"github.com/zuzuka28/logseq-selfhost/gateway/internal/handler/rest/web"
	modelidentity "github.com/zuzuka28/logseq-selfhost/gateway/internal/model/identity"
	modelspace "github.com/zuzuka28/logseq-selfhost/gateway/internal/model/space"
	"github.com/zuzuka28/logseq-selfhost/gateway/internal/repository/bridge"
	"github.com/zuzuka28/logseq-selfhost/gateway/internal/repository/oidc"
	repositorysession "github.com/zuzuka28/logseq-selfhost/gateway/internal/repository/session"
	servicesession "github.com/zuzuka28/logseq-selfhost/gateway/internal/service/session"
	servicespace "github.com/zuzuka28/logseq-selfhost/gateway/internal/service/space"
)

// Runtime holds the process-owned server and upgraded-connection manager.
type Runtime struct {
	Server  *http.Server
	Handler *web.Handler
}

// InitGateway constructs repositories, services and the HTTP surface.
//
//nolint:contextcheck // ReverseProxy callbacks use each incoming request context, never the startup context.
func InitGateway(ctx context.Context, cfg config.Config, logger *slog.Logger) (*Runtime, error) {
	secret, err := base64.StdEncoding.DecodeString(cfg.SessionSecret)
	if err != nil {
		return nil, fmt.Errorf("decode session key: %w", err)
	}

	store, err := repositorysession.NewRepository(
		filepath.Join(cfg.DataDirectory, "sessions"),
		secret,
	)
	if err != nil {
		return nil, fmt.Errorf("initialize session repository: %w", err)
	}

	client := &http.Client{ //nolint:exhaustruct // Default transport uses the system trust store.
		Timeout: 10 * time.Second}

	identityProvider, err := oidc.NewRepository(
		ctx,
		oidc.Opts{
			Issuer:       cfg.OIDC.Issuer,
			ClientID:     cfg.OIDC.ClientID,
			ClientSecret: cfg.OIDC.ClientSecret,
			RedirectURL:  strings.TrimRight(cfg.PublicURL, "/") + "/selfhost/callback",
		},
		client,
	)
	if err != nil {
		return nil, fmt.Errorf("initialize identity provider: %w", err)
	}

	session, err := servicesession.NewService(store, identityProvider, modelidentity.Policy{
		Type: cfg.TenantType, UserIDs: cfg.AllowedUserIDs, Groups: cfg.AllowedGroups}, time.Now)
	if err != nil {
		return nil, fmt.Errorf("initialize session service: %w", err)
	}

	signer, err := bridge.NewRepository(
		cfg.DataDirectory,
		cfg.TenantID,
		strings.TrimRight(cfg.PublicURL, "/")+"/selfhost/",
		time.Now,
	)
	if err != nil {
		return nil, fmt.Errorf("initialize bridge signer: %w", err)
	}

	catalog, err := servicespace.NewService(mapSpaces(cfg.Spaces))
	if err != nil {
		return nil, fmt.Errorf("initialize space service: %w", err)
	}

	profile, assets, err := initUserData(cfg.DataDirectory, secret, session)
	if err != nil {
		return nil, fmt.Errorf("initialize user data services: %w", err)
	}

	handler, err := web.NewHandler(
		web.Opts{PublicURL: strings.TrimRight(cfg.PublicURL, "/"), TenantID: cfg.TenantID,
			WebURL: cfg.WebURL, SyncURL: cfg.SyncURL, PortalURL: cfg.PortalURL, Portal: len(cfg.Spaces) > 0},
		web.Dependencies{Session: session, Token: signer, Space: catalog, Profile: profile, Asset: assets},
		logger,
	)
	if err != nil {
		return nil, fmt.Errorf("initialize gateway handler: %w", err)
	}

	server := &http.Server{ //nolint:exhaustruct // Streaming sync must not have a whole-response timeout.
		Addr:              cfg.ListenAddress,
		Handler:           handler,
		ReadHeaderTimeout: 10 * time.Second,
		IdleTimeout:       90 * time.Second,
		MaxHeaderBytes:    32 * 1024,
	}

	return &Runtime{Server: server, Handler: handler}, nil
}

func mapSpaces(configured []config.Space) []modelspace.Space {
	spaces := make([]modelspace.Space, 0, len(configured))
	for _, space := range configured {
		spaces = append(spaces, modelspace.Space{
			ID: space.ID, Name: space.Name, URL: space.URL,
			Policy: modelidentity.Policy{
				Type: space.TenantType, UserIDs: space.AllowedUserIDs, Groups: space.AllowedGroups},
		})
	}

	return spaces
}
