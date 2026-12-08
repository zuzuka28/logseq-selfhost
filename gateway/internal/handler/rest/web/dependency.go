package web

import (
	"context"

	modellogin "github.com/zuzuka28/logseq-selfhost/gateway/internal/model/login"
	modelsession "github.com/zuzuka28/logseq-selfhost/gateway/internal/model/session"
)

type (
	// SessionService authorizes requests against one tenant.
	SessionService interface {
		Begin(
			ctx context.Context,
			cmd modellogin.BeginServiceCommand,
		) (*modellogin.BeginResponse, error)
		Exchange(
			ctx context.Context,
			cmd modellogin.ExchangeServiceCommand,
		) (*modellogin.ExchangeResponse, error)
		Fetch(
			ctx context.Context,
			qry modelsession.FetchServiceQuery,
		) (*modelsession.Session, error)
		Delete(ctx context.Context, cmd modelsession.DeleteServiceCommand) error
	}
	// TokenRepository issues tenant-scoped bridge credentials.
	TokenRepository interface {
		Sign(ctx context.Context, qry modelsession.SignRepositoryQuery) (string, error)
		Keys() map[string]any
	}
)
