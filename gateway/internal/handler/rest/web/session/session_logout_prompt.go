package session

import (
	"context"

	"github.com/zuzuka28/logseq-selfhost/gateway/internal/handler/rest/web/gen"
	"github.com/zuzuka28/logseq-selfhost/gateway/internal/handler/rest/web/response"
)

// SessionLogoutPrompt asks the user to preserve unsynced local data before logout.
func (*Handler) SessionLogoutPrompt(
	_ context.Context,
	_ gen.SessionLogoutPromptRequestObject,
) (gen.SessionLogoutPromptResponseObject, error) {
	const body = `<p>Wait for synchronization to finish or export your local changes.
Signing out clears graph caches, plugin profiles, pending profile operations, and unresolved
conflicts in this browser. Synchronized graphs and plugin profiles remain on the server.</p>
<form method="post"><button>Sign out and clear browser data</button></form>
<p><a href="/">Go back</a></p>`

	return response.HTML("Sign out of Logseq", body), nil
}
