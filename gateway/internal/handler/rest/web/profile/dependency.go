package profile

import (
	"context"

	modelprofile "github.com/zuzuka28/logseq-selfhost/gateway/internal/model/profile"
)

// Service synchronizes documents belonging to the authenticated user.
type Service interface {
	Push(ctx context.Context, cmd modelprofile.PushServiceCommand) (*modelprofile.PushResponse, error)
	Pull(ctx context.Context, qry modelprofile.PullServiceQuery) (*modelprofile.PullResponse, error)
}
