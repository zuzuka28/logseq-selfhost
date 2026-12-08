package session

import (
	"context"
	"fmt"

	"github.com/zuzuka28/logseq-selfhost/gateway/internal/handler/rest/web/gen"
	"github.com/zuzuka28/logseq-selfhost/gateway/internal/handler/rest/web/request"
	modelidentity "github.com/zuzuka28/logseq-selfhost/gateway/internal/model/identity"
	modelprofile "github.com/zuzuka28/logseq-selfhost/gateway/internal/model/profile"
	modelsession "github.com/zuzuka28/logseq-selfhost/gateway/internal/model/session"
)

// SessionFetch exposes only short-lived internal bridge tokens to the browser.
func (h *Handler) SessionFetch(
	ctx context.Context,
	_ gen.SessionFetchRequestObject,
) (gen.SessionFetchResponseObject, error) {
	tokens, err := h.prepareTokens(ctx)
	if err != nil {
		return nil, fmt.Errorf("prepare browser credentials: %w", err)
	}

	return gen.SessionFetch200JSONResponse(*tokens), nil
}

func (h *Handler) prepareTokens(ctx context.Context) (*gen.Tokens, error) {
	current := request.From(ctx).Session
	if current == nil {
		return nil, modelidentity.ErrDenied
	}

	localKey, err := h.profile.PrepareKey(ctx, modelprofile.PrepareKeyServiceQuery{
		Seed: current.LocalKey,
	})
	if err != nil {
		return nil, fmt.Errorf("prepare persistent user encryption marker: %w", err)
	}

	token, err := h.token.Sign(ctx, modelsession.SignRepositoryQuery{Session: *current})
	if err != nil {
		return nil, fmt.Errorf("sign browser credentials: %w", err)
	}

	return &gen.Tokens{
		IdToken:      token,
		AccessToken:  token,
		RefreshToken: localKey,
		TokenType:    "Bearer",
		ExpiresIn:    300,
	}, nil
}
