package session

import (
	"context"

	modellogin "github.com/zuzuka28/logseq-selfhost/gateway/internal/model/login"
	modelprofile "github.com/zuzuka28/logseq-selfhost/gateway/internal/model/profile"
	modelsession "github.com/zuzuka28/logseq-selfhost/gateway/internal/model/session"
)

type (
	// Service owns browser login and session revocation.
	Service interface {
		Begin(ctx context.Context, cmd modellogin.BeginServiceCommand) (*modellogin.BeginResponse, error)
		Exchange(
			ctx context.Context,
			cmd modellogin.ExchangeServiceCommand,
		) (*modellogin.ExchangeResponse, error)
		Delete(ctx context.Context, cmd modelsession.DeleteServiceCommand) error
	}
	// TokenRepository issues tenant-scoped bridge credentials.
	TokenRepository interface {
		Sign(ctx context.Context, qry modelsession.SignRepositoryQuery) (string, error)
		Keys() map[string]any
	}
	// KeyService preserves the user's private encryption marker between sessions.
	KeyService interface {
		PrepareKey(ctx context.Context, qry modelprofile.PrepareKeyServiceQuery) (string, error)
	}
	// ConnectionCloser revokes sockets associated with a browser session.
	ConnectionCloser interface {
		CloseSessionConnections(id string)
	}
)
