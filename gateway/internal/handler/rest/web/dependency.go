package web

import (
	"context"

	modellogin "github.com/zuzuka28/logseq-selfhost/gateway/internal/model/login"
	modelasset "github.com/zuzuka28/logseq-selfhost/gateway/internal/model/pluginasset"
	modelprofile "github.com/zuzuka28/logseq-selfhost/gateway/internal/model/profile"
	modelsession "github.com/zuzuka28/logseq-selfhost/gateway/internal/model/session"
	modelspace "github.com/zuzuka28/logseq-selfhost/gateway/internal/model/space"
)

type (
	// AssetService issues resource-only grants and retrieves persisted plugin files.
	AssetService interface {
		Grant(ctx context.Context, sessionID string) (string, error)
		Fetch(ctx context.Context, qry modelasset.FetchServiceQuery) (*modelasset.Asset, error)
	}

	// ProfileService persists plugin state for the authenticated user.
	ProfileService interface {
		PrepareKey(ctx context.Context, qry modelprofile.PrepareKeyServiceQuery) (string, error)
		Fetch(ctx context.Context, qry modelprofile.FetchServiceQuery) (*modelprofile.Document, error)
		Save(ctx context.Context, cmd modelprofile.SaveServiceCommand) error
		Delete(ctx context.Context, cmd modelprofile.DeleteServiceCommand) error
		Search(ctx context.Context, qry modelprofile.SearchServiceQuery) ([]modelprofile.Document, error)
	}
	// Dependencies contains the services consumed by the HTTP surface.
	Dependencies struct {
		Session SessionService
		Token   TokenRepository
		Space   SpaceService
		Profile ProfileService
		Asset   AssetService
	}

	// SpaceService filters the provisioned catalog by verified user identity.
	SpaceService interface {
		Search(ctx context.Context, qry modelspace.SearchServiceQuery) (*modelspace.SearchResponse, error)
	}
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
