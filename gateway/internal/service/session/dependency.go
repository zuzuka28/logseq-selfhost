package session

import (
	"context"

	modellogin "github.com/zuzuka28/logseq-selfhost/gateway/internal/model/login"
	modelsession "github.com/zuzuka28/logseq-selfhost/gateway/internal/model/session"
)

type (
	// Repository owns authenticated encrypted records.
	Repository interface {
		Fetch(
			ctx context.Context,
			qry modelsession.FetchRepositoryQuery,
		) (*modelsession.Session, error)
		Save(ctx context.Context, cmd modelsession.SaveRepositoryCommand) error
		Delete(ctx context.Context, cmd modelsession.DeleteRepositoryCommand) error
	}
	// IdentityProvider performs verified OpenID Connect exchanges.
	IdentityProvider interface {
		Begin(ctx context.Context, cmd modellogin.BeginRepositoryCommand) (string, error)
		Exchange(
			ctx context.Context,
			cmd modellogin.ExchangeRepositoryCommand,
		) (*modellogin.Result, error)
		Refresh(
			ctx context.Context,
			cmd modellogin.RefreshRepositoryCommand,
		) (*modellogin.Result, error)
		Revoke(ctx context.Context, cmd modellogin.RevokeRepositoryCommand) error
	}
)
