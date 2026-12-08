package session

import (
	"context"
	"html"

	"github.com/zuzuka28/logseq-selfhost/gateway/internal/handler/rest/web/gen"
	"github.com/zuzuka28/logseq-selfhost/gateway/internal/handler/rest/web/request"
	"github.com/zuzuka28/logseq-selfhost/gateway/internal/handler/rest/web/response"
	modelidentity "github.com/zuzuka28/logseq-selfhost/gateway/internal/model/identity"
)

// SessionAccount provides account actions without the upstream Cognito UI.
func (h *Handler) SessionAccount(
	ctx context.Context,
	_ gen.SessionAccountRequestObject,
) (gen.SessionAccountResponseObject, error) {
	current := request.From(ctx).Session
	if current == nil {
		return nil, modelidentity.ErrDenied
	}

	return response.HTML(
		"Logseq",
		`<p>Tenant: `+html.EscapeString(h.opts.TenantID)+`</p><p>User: `+
			html.EscapeString(
				current.Identity.Username,
			)+`</p><p><a href="/">Open graphs</a></p>`+
			`<p><a href="/selfhost/logout">Sign out</a></p>`,
	), nil
}
