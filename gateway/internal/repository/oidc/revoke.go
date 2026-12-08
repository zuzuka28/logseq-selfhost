package oidc

import (
	"context"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"

	modellogin "github.com/zuzuka28/logseq-selfhost/gateway/internal/model/login"
)

// Revoke invalidates an identity-provider refresh token when supported.
func (r *Repository) Revoke(ctx context.Context, cmd modellogin.RevokeRepositoryCommand) error {
	if r.revocationURL == "" {
		return nil
	}

	form := url.Values{"token": {cmd.RefreshToken}, "token_type_hint": {"refresh_token"},
		"client_id": {r.oauth.ClientID}, "client_secret": {r.oauth.ClientSecret}}

	req, err := http.NewRequestWithContext(
		ctx,
		http.MethodPost,
		r.revocationURL,
		strings.NewReader(form.Encode()),
	)
	if err != nil {
		return fmt.Errorf("prepare token revocation: %w", err)
	}

	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")

	resp, err := r.client.Do(req)
	if err != nil {
		return fmt.Errorf("revoke provider token: %w", err)
	}

	defer func() { _ = resp.Body.Close() }()

	_, _ = io.Copy(io.Discard, io.LimitReader(resp.Body, 4096))
	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("token revocation status %d: %w", resp.StatusCode, errStatus)
	}

	return nil
}
