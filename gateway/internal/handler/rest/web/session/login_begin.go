package session

import (
	"context"
	"fmt"
	"net/http"

	"github.com/zuzuka28/logseq-selfhost/gateway/internal/handler/rest/web/gen"
	"github.com/zuzuka28/logseq-selfhost/gateway/internal/handler/rest/web/request"
	"github.com/zuzuka28/logseq-selfhost/gateway/internal/handler/rest/web/response"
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

	return response.Response{Status: http.StatusFound, Headers: http.Header{
		"Location": {
			result.URL,
		},
		"Set-Cookie": {browserCookie(request.LoginCookie, result.ID, 600)},
	}, Body: ""}, nil
}
