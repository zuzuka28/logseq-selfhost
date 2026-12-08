package profile

import (
	"context"

	modelprofile "github.com/zuzuka28/logseq-selfhost/gateway/internal/model/profile"
)

// Repository persists profile documents on the tenant's data volume.
type Repository interface {
	Push(ctx context.Context, cmd modelprofile.PushRepositoryCommand) (*modelprofile.PushResponse, error)
	Pull(ctx context.Context, qry modelprofile.PullRepositoryQuery) (*modelprofile.PullResponse, error)
	Fetch(ctx context.Context, qry modelprofile.FetchRepositoryQuery) (*modelprofile.Document, error)
	Save(ctx context.Context, cmd modelprofile.SaveRepositoryCommand) error
}
