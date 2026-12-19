package session

import (
	"context"
	"fmt"

	"github.com/zuzuka28/logseq-selfhost/gateway/internal/handler/rest/web/gen"
	"github.com/zuzuka28/logseq-selfhost/gateway/internal/handler/rest/web/request"
	"github.com/zuzuka28/logseq-selfhost/gateway/internal/handler/rest/web/response"
	modelsession "github.com/zuzuka28/logseq-selfhost/gateway/internal/model/session"
)

// SessionDelete revokes access, closes active sockets and clears cached graph data.
func (h *Handler) SessionDelete(
	ctx context.Context,
	_ gen.SessionDeleteRequestObject,
) (gen.SessionDeleteResponseObject, error) {
	id := request.From(ctx).ID

	err := h.session.Delete(ctx, modelsession.DeleteServiceCommand{ID: id})
	if err != nil {
		return nil, fmt.Errorf("revoke browser session: %w", err)
	}

	h.connections.CloseSessionConnections(id)

	page := response.HTML(
		"You have signed out of Logseq",
		`<p>Browser data has been cleared.</p><p><a href="/selfhost/login">Sign in</a></p>`,
	)
	page.Headers.Set("Clear-Site-Data", `"cache", "storage"`)
	page.Headers.Add("Set-Cookie", browserCookie(request.SessionCookie, "", -1))
	page.Headers.Add("Set-Cookie", browserCookie(request.LoginCookie, "", -1))

	return page, nil
}
