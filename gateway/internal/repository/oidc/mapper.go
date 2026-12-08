package oidc

import (
	"fmt"
	"time"

	"github.com/coreos/go-oidc/v3/oidc"
	modelidentity "github.com/zuzuka28/logseq-selfhost/gateway/internal/model/identity"
	modellogin "github.com/zuzuka28/logseq-selfhost/gateway/internal/model/login"
	"golang.org/x/oauth2"
)

func mapResult(idToken *oidc.IDToken, token *oauth2.Token) (*modellogin.Result, error) {
	var claims struct {
		UserID        string   `json:"logseq_user_id"`
		Username      string   `json:"preferred_username"`
		Email         string   `json:"email"`
		EmailVerified bool     `json:"email_verified"`
		Groups        []string `json:"groups"`
	}

	err := idToken.Claims(&claims)
	if err != nil {
		return nil, fmt.Errorf("decode verified claims: %w", err)
	}

	refreshAt := time.Now().Add(5 * time.Minute)
	if !token.Expiry.IsZero() && token.Expiry.Before(refreshAt) {
		refreshAt = token.Expiry
	}

	if idToken.Expiry.Before(refreshAt) {
		refreshAt = idToken.Expiry
	}

	return &modellogin.Result{
		Identity: modelidentity.Identity{
			Subject:       idToken.Subject,
			UserID:        claims.UserID,
			Username:      claims.Username,
			Email:         claims.Email,
			EmailVerified: claims.EmailVerified,
			Groups:        claims.Groups,
		},
		RefreshToken: token.RefreshToken, RefreshAt: refreshAt,
	}, nil
}
