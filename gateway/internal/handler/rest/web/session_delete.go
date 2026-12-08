package web

import (
	"context"
	"fmt"

	"github.com/zuzuka28/logseq-selfhost/gateway/internal/handler/rest/web/gen"
	modelsession "github.com/zuzuka28/logseq-selfhost/gateway/internal/model/session"
)

// SessionDelete revokes access, closes active sockets and clears cached graph data.
func (h *Handler) SessionDelete(
	ctx context.Context,
	_ gen.SessionDeleteRequestObject,
) (gen.SessionDeleteResponseObject, error) {
	id := requestFrom(ctx).ID

	err := h.session.Delete(ctx, modelsession.DeleteServiceCommand{ID: id})
	if err != nil {
		return nil, fmt.Errorf("revoke browser session: %w", err)
	}

	h.closeSessionConnections(id)

	response := htmlResponse(
		"You have signed out of Logseq",
		`<p>Browser data has been cleared.</p><p><a href="/selfhost/login">Sign in</a></p>`,
	)
	response.headers.Set("Clear-Site-Data", `"cache", "storage"`)
	response.headers.Add("Set-Cookie", browserCookie(sessionCookie, "", -1))
	response.headers.Add("Set-Cookie", browserCookie(loginCookie, "", -1))

	return response, nil
}
