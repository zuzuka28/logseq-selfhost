package pluginasset

import (
	"context"

	modelasset "github.com/zuzuka28/logseq-selfhost/gateway/internal/model/pluginasset"
)

// Service issues resource-only grants and retrieves persisted plugin files.
type Service interface {
	Grant(ctx context.Context, sessionID string) (string, error)
	Fetch(ctx context.Context, qry modelasset.FetchServiceQuery) (*modelasset.Asset, error)
}
