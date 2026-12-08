package web

import (
	"context"
	"fmt"
	"net/http"

	"github.com/zuzuka28/logseq-selfhost/gateway/internal/handler/rest/web/gen"
	modellogin "github.com/zuzuka28/logseq-selfhost/gateway/internal/model/login"
)

// LoginBegin starts a browser-bound OIDC flow.
func (h *Handler) LoginBegin(
	ctx context.Context,
	_ gen.LoginBeginRequestObject,
) (gen.LoginBeginResponseObject, error) {
	result, err := h.session.Begin(ctx, modellogin.BeginServiceCommand{})
	if err != nil {
		return nil, fmt.Errorf("begin login: %w", err)
	}

	return wireResponse{status: http.StatusFound, headers: http.Header{
		"Location": {
			result.URL,
		},
		"Set-Cookie": {browserCookie(loginCookie, result.ID, 600)},
	}, body: ""}, nil
}
