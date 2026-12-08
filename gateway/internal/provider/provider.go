// Package provider builds the gateway dependency graph.
package provider

import (
	"context"
	"encoding/base64"
	"errors"
	"fmt"
	"log/slog"
	"net/http"
	"strings"
	"time"

	"github.com/zuzuka28/logseq-selfhost/gateway/internal/config"
	"github.com/zuzuka28/logseq-selfhost/gateway/internal/handler/rest/web"
	"github.com/zuzuka28/logseq-selfhost/gateway/internal/repository/bridge"
)

// Runtime holds the process-owned server and upgraded-connection manager.
type Runtime struct {
	Server  *http.Server
	Handler *web.Handler
	data    *userData
}

// InitGateway constructs repositories, services and the HTTP surface.
func InitGateway(ctx context.Context, cfg config.Config, logger *slog.Logger) (*Runtime, error) {
	secret, err := base64.StdEncoding.DecodeString(cfg.SessionSecret)
	if err != nil {
		return nil, fmt.Errorf("decode session key: %w", err)
	}

	session, err := initSession(ctx, cfg, secret)
	if err != nil {
		return nil, err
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

	data, err := initUserData(ctx, cfg.DataDirectory, cfg.UserID, secret, session)
	if err != nil {
		return nil, fmt.Errorf("initialize user data services: %w", err)
	}

	handler, err := web.NewHandler(
		web.Opts{PublicURL: strings.TrimRight(cfg.PublicURL, "/"), TenantID: cfg.TenantID,
			WebURL: cfg.WebURL, SyncURL: cfg.SyncURL},
		web.Dependencies{Session: session, Token: signer, Profile: data.profile, Asset: data.assets},
		logger,
	)
	if err != nil {
		return nil, errors.Join(fmt.Errorf("initialize gateway handler: %w", err), data.store.Close())
	}

	server := &http.Server{ //nolint:exhaustruct // Streaming sync must not have a whole-response timeout.
		Addr:              cfg.ListenAddress,
		Handler:           handler,
		ReadHeaderTimeout: 10 * time.Second,
		IdleTimeout:       90 * time.Second,
		MaxHeaderBytes:    32 * 1024,
	}

	return &Runtime{Server: server, Handler: handler, data: data}, nil
}

// Close releases the tenant database after HTTP shutdown and closes upgraded sockets.
func (r *Runtime) Close() error {
	r.Handler.CloseConnections()

	err := r.data.store.Close()
	if err != nil {
		return fmt.Errorf("close gateway resources: %w", err)
	}

	return nil
}
