package oidc

import (
	"context"
	"fmt"

	"github.com/coreos/go-oidc/v3/oidc"
	modellogin "github.com/zuzuka28/logseq-selfhost/gateway/internal/model/login"
	"golang.org/x/oauth2"
)

// Begin builds an authorization request with state, nonce and S256 PKCE.
func (r *Repository) Begin(
	ctx context.Context,
	cmd modellogin.BeginRepositoryCommand,
) (string, error) {
	err := ctx.Err()
	if err != nil {
		return "", fmt.Errorf("begin login context: %w", err)
	}

	return r.oauth.AuthCodeURL(cmd.Pending.State, oidc.Nonce(cmd.Pending.Nonce),
		oauth2.S256ChallengeOption(cmd.Pending.Verifier)), nil
}
