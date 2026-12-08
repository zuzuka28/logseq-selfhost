package pluginasset

import (
	"context"

	modelasset "github.com/zuzuka28/logseq-selfhost/gateway/internal/model/pluginasset"
	modelsession "github.com/zuzuka28/logseq-selfhost/gateway/internal/model/session"
)

type (
	// FileRepository provides durable user-scoped resource storage.
	FileRepository interface {
		Fetch(ctx context.Context, qry modelasset.FetchRepositoryQuery) (*modelasset.Asset, error)
		Save(ctx context.Context, cmd modelasset.SaveRepositoryCommand) error
	}

	// Repository persists downloaded plugin files on the tenant volume.
	Repository interface {
		Fetch(ctx context.Context, qry modelasset.FetchRepositoryQuery) (*modelasset.Asset, error)
	}
	// GrantRepository creates grants that can only be used for plugin assets.
	GrantRepository interface {
		Seal(ctx context.Context, sessionID string) (string, error)
		Open(ctx context.Context, grant string) (string, error)
	}
	// SessionService revalidates expiry, logout and membership for every asset request.
	SessionService interface {
		Fetch(ctx context.Context, qry modelsession.FetchServiceQuery) (*modelsession.Session, error)
	}
)
