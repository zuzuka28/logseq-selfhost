package session

import (
	"context"
	"fmt"

	"github.com/zuzuka28/logseq-selfhost/gateway/internal/handler/rest/web/gen"
)

// SessionRefresh uses the HttpOnly cookie rather than the submitted form token.
func (h *Handler) SessionRefresh(
	ctx context.Context,
	_ gen.SessionRefreshRequestObject,
) (gen.SessionRefreshResponseObject, error) {
	tokens, err := h.prepareTokens(ctx)
	if err != nil {
		return nil, fmt.Errorf("refresh browser credentials: %w", err)
	}

	return gen.SessionRefresh200JSONResponse(*tokens), nil
}
