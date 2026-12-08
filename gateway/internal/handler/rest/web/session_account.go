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

	return htmlResponse(
		"Logseq",
		`<p>Тенант: `+html.EscapeString(h.opts.TenantID)+`</p><p>Пользователь: `+
			html.EscapeString(
				current.Identity.Username,
			)+`</p><p><a href="/">Открыть графы</a></p><p><a href="/selfhost/logout">Выйти</a></p>`,
	), nil
}
