package web

import (
	"context"

	"github.com/zuzuka28/logseq-selfhost/gateway/internal/handler/rest/web/gen"
)

// SessionLogoutPrompt asks the user to preserve unsynced local data before logout.
func (*Handler) SessionLogoutPrompt(
	_ context.Context,
	_ gen.SessionLogoutPromptRequestObject,
) (gen.SessionLogoutPromptResponseObject, error) {
	const body = `<p>Дождитесь завершения синхронизации или экспортируйте локальные изменения.
Выход удалит кэш графов из этого браузера; синхронизированные графы останутся на сервере.</p>
<form method="post"><button>Выйти и очистить данные браузера</button></form>
<p><a href="/">Вернуться</a></p>`

	return htmlResponse("Выход из Logseq", body), nil
}
