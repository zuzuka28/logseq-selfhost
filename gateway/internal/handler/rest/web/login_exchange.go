package web

import (
	"context"
	"errors"
	"fmt"
	"net/http"

	"github.com/zuzuka28/logseq-selfhost/gateway/internal/handler/rest/web/gen"
	modelidentity "github.com/zuzuka28/logseq-selfhost/gateway/internal/model/identity"
	modellogin "github.com/zuzuka28/logseq-selfhost/gateway/internal/model/login"
	modelsession "github.com/zuzuka28/logseq-selfhost/gateway/internal/model/session"
)

// LoginExchange consumes the authorization code and rotates the browser session.
func (h *Handler) LoginExchange(
	ctx context.Context,
	request gen.LoginExchangeRequestObject,
) (gen.LoginExchangeResponseObject, error) {
	metadata := requestFrom(ctx)

	if request.Params.State == nil || request.Params.Code == nil {
		return gen.LoginExchange403Response{}, nil
	}

	result, err := h.session.Exchange(ctx, modellogin.ExchangeServiceCommand{
		ID: metadata.PendingID, State: *request.Params.State, Code: *request.Params.Code})
	if err != nil {
		return nil, fmt.Errorf(
			"exchange tenant login: %w",
			errors.Join(err, modelidentity.ErrDenied),
		)
	}

	if metadata.ID != "" {
		_ = h.session.Delete(ctx, modelsession.DeleteServiceCommand{ID: metadata.ID})
		h.closeSessionConnections(metadata.ID)
	}

	return wireResponse{status: http.StatusFound, headers: http.Header{
		"Location": {"/"},
		"Set-Cookie": {
			browserCookie(sessionCookie, result.ID, 8*60*60),
			browserCookie(loginCookie, "", -1),
		},
	}, body: ""}, nil
}
