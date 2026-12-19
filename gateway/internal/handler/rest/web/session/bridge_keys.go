package session

import (
	"context"

	"github.com/zuzuka28/logseq-selfhost/gateway/internal/handler/rest/web/gen"
)

// BridgeKeys publishes only this tenant's public verification key.
func (h *Handler) BridgeKeys(
	_ context.Context,
	_ gen.BridgeKeysRequestObject,
) (gen.BridgeKeysResponseObject, error) {
	return gen.BridgeKeys200JSONResponse(h.token.Keys()), nil
}
