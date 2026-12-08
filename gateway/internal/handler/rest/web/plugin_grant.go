package web

import (
	"context"
	"fmt"

	"github.com/zuzuka28/logseq-selfhost/gateway/internal/handler/rest/web/gen"
)

// PluginGrant issues an asset-only grant that cannot authorize graph or profile APIs.
func (h *Handler) PluginGrant(
	ctx context.Context,
	_ gen.PluginGrantRequestObject,
) (gen.PluginGrantResponseObject, error) {
	grant, err := h.asset.Grant(ctx, requestFrom(ctx).ID)
	if err != nil {
		return nil, fmt.Errorf("issue plugin asset grant: %w", err)
	}

	return gen.PluginGrant200JSONResponse{Grant: grant}, nil
}
