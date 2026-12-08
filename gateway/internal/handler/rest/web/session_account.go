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
		spacesLink = `<p><a href="` + html.EscapeString(h.opts.PortalURL) + `">Сменить пространство</a></p>`
	}

	return htmlResponse(
		"Logseq",
		`<p>Тенант: `+html.EscapeString(h.opts.TenantID)+`</p><p>Пользователь: `+
			html.EscapeString(
				current.Identity.Username,
			)+`</p><p><a href="/">Открыть графы</a></p>`+spacesLink+
			`<p><a href="/selfhost/logout">Выйти</a></p>`,
	), nil
}
