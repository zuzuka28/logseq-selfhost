package oidc

import (
	"context"
	"fmt"

	"github.com/coreos/go-oidc/v3/oidc"
	modelidentity "github.com/zuzuka28/logseq-selfhost/gateway/internal/model/identity"
	modellogin "github.com/zuzuka28/logseq-selfhost/gateway/internal/model/login"
	"golang.org/x/oauth2"
)

// Exchange verifies the authorization code, ID-token signature, audience and nonce.
func (r *Repository) Exchange(
	ctx context.Context,
	cmd modellogin.ExchangeRepositoryCommand,
) (*modellogin.Result, error) {
	ctx = oidc.ClientContext(ctx, r.client)

	token, err := r.oauth.Exchange(ctx, cmd.Code, oauth2.VerifierOption(cmd.Pending.Verifier))
	if err != nil {
		return nil, fmt.Errorf("exchange authorization code: %w", err)
	}

	idToken, err := r.verifyToken(ctx, token)
	if err != nil {
		return nil, fmt.Errorf("verify exchanged ID token: %w", err)
	}

	if idToken.Nonce != cmd.Pending.Nonce {
		return nil, fmt.Errorf("validate login nonce: %w", modelidentity.ErrDenied)
	}

	return mapResult(idToken, token)
}

func (r *Repository) verifyToken(ctx context.Context, token *oauth2.Token) (*oidc.IDToken, error) {
	raw, ok := token.Extra("id_token").(string)
	if !ok || raw == "" {
		return nil, fmt.Errorf("missing ID token: %w", modelidentity.ErrDenied)
	}

	idToken, err := r.verifier.Verify(ctx, raw)
	if err != nil {
		return nil, fmt.Errorf("verify provider ID token: %w", err)
	}

	return idToken, nil
}
