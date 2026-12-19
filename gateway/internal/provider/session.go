package provider

import (
	"context"
	"fmt"
	"net/http"
	"path/filepath"
	"strings"
	"time"

	"github.com/zuzuka28/logseq-selfhost/gateway/internal/config"
	modelidentity "github.com/zuzuka28/logseq-selfhost/gateway/internal/model/identity"
	"github.com/zuzuka28/logseq-selfhost/gateway/internal/repository/oidc"
	repositorysession "github.com/zuzuka28/logseq-selfhost/gateway/internal/repository/session"
	servicesession "github.com/zuzuka28/logseq-selfhost/gateway/internal/service/session"
)

func initSession(ctx context.Context, cfg config.Config, secret []byte) (*servicesession.Service, error) {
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
		UserID: cfg.UserID}, time.Now)
	if err != nil {
		return nil, fmt.Errorf("initialize session service: %w", err)
	}

	return session, nil
}
