package web

import (
	"context"
	"html"

	"github.com/zuzuka28/logseq-selfhost/gateway/internal/handler/rest/web/gen"
	modelidentity "github.com/zuzuka28/logseq-selfhost/gateway/internal/model/identity"
)

// SessionAccount provides account actions without the upstream Cognito UI.
func (h *Handler) SessionAccount(
	ctx context.Context,
	_ gen.SessionAccountRequestObject,
) (gen.SessionAccountResponseObject, error) {
	current := requestFrom(ctx).Session
	if current == nil {
		return nil, modelidentity.ErrDenied
	}

	spacesLink := ""
	if h.opts.PortalURL != "" {
		spacesLink = `<p><a href="` + html.EscapeString(h.opts.PortalURL) + `">Switch space</a></p>`
	}

	return htmlResponse(
		"Logseq",
		`<p>Tenant: `+html.EscapeString(h.opts.TenantID)+`</p><p>User: `+
			html.EscapeString(
				current.Identity.Username,
			)+`</p><p><a href="/">Open graphs</a></p>`+spacesLink+
			`<p><a href="/selfhost/logout">Sign out</a></p>`,
	), nil
}
