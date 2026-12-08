package profile

import (
	"context"

	modelprofile "github.com/zuzuka28/logseq-selfhost/gateway/internal/model/profile"
)

// Repository persists profile documents on the tenant's data volume.
type Repository interface {
	Fetch(ctx context.Context, qry modelprofile.FetchRepositoryQuery) (*modelprofile.Document, error)
	Save(ctx context.Context, cmd modelprofile.SaveRepositoryCommand) error
	Delete(ctx context.Context, cmd modelprofile.DeleteRepositoryCommand) error
	Search(ctx context.Context, qry modelprofile.SearchRepositoryQuery) ([]modelprofile.Document, error)
}
