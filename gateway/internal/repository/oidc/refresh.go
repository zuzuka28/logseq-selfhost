package oidc

import (
	"context"
	"fmt"
	"time"

	"github.com/coreos/go-oidc/v3/oidc"
	modelidentity "github.com/zuzuka28/logseq-selfhost/gateway/internal/model/identity"
	modellogin "github.com/zuzuka28/logseq-selfhost/gateway/internal/model/login"
	"golang.org/x/oauth2"
)

// Refresh obtains and verifies fresh ID claims, bound to the original subject.
func (r *Repository) Refresh(
	ctx context.Context,
	cmd modellogin.RefreshRepositoryCommand,
) (*modellogin.Result, error) {
	ctx = oidc.ClientContext(ctx, r.client)
	previous := &oauth2.Token{
		AccessToken:  "",
		TokenType:    "",
		ExpiresIn:    0,
		RefreshToken: cmd.RefreshToken,
		Expiry:       time.Unix(1, 0),
	}

	token, err := r.oauth.TokenSource(ctx, previous).Token()
	if err != nil {
		return nil, fmt.Errorf("refresh OIDC token: %w", err)
	}

	idToken, err := r.verifyToken(ctx, token)
	if err != nil {
		return nil, fmt.Errorf("verify refreshed ID token: %w", err)
	}

	if idToken.Subject != cmd.Subject {
		return nil, fmt.Errorf("validate refresh subject: %w", modelidentity.ErrDenied)
	}

	return mapResult(idToken, token)
}
