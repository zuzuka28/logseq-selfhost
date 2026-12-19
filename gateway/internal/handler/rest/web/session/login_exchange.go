package session

import (
	"context"
	"errors"
	"fmt"
	"net/http"

	"github.com/zuzuka28/logseq-selfhost/gateway/internal/handler/rest/web/gen"
	httprequest "github.com/zuzuka28/logseq-selfhost/gateway/internal/handler/rest/web/request"
	"github.com/zuzuka28/logseq-selfhost/gateway/internal/handler/rest/web/response"
	modelidentity "github.com/zuzuka28/logseq-selfhost/gateway/internal/model/identity"
	modellogin "github.com/zuzuka28/logseq-selfhost/gateway/internal/model/login"
	modelsession "github.com/zuzuka28/logseq-selfhost/gateway/internal/model/session"
)

// LoginExchange consumes the authorization code and rotates the browser session.
func (h *Handler) LoginExchange(
	ctx context.Context,
	request gen.LoginExchangeRequestObject,
) (gen.LoginExchangeResponseObject, error) {
	metadata := httprequest.From(ctx)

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

	h.revokePreviousSession(ctx, metadata.ID)

	return prepareLoginResponse(result.ID), nil
}

func (h *Handler) revokePreviousSession(ctx context.Context, id string) {
	if id == "" {
		return
	}

	_ = h.session.Delete(ctx, modelsession.DeleteServiceCommand{ID: id})
	h.connections.CloseSessionConnections(id)
}

func prepareLoginResponse(id string) response.Response {
	return response.Response{Status: http.StatusFound, Headers: http.Header{
		"Location": {"/"},
		"Set-Cookie": {
			browserCookie(httprequest.SessionCookie, id, 8*60*60),
			browserCookie(httprequest.LoginCookie, "", -1),
		},
	}, Body: ""}
}
