// Package oidc adapts a standards-compliant OpenID Connect provider.
package oidc

import (
	"context"
	"fmt"
	"net/http"
	"net/url"
	"time"

	"github.com/coreos/go-oidc/v3/oidc"
	"golang.org/x/oauth2"
)

type (
	// Opts configures a confidential authorization-code client.
	Opts struct {
		Issuer       string
		ClientID     string
		ClientSecret string
		RedirectURL  string
	}
	// Repository exchanges and verifies tokens with an injected HTTP client.
	Repository struct {
		provider      *oidc.Provider
		verifier      *oidc.IDTokenVerifier
		oauth         oauth2.Config
		client        *http.Client
		revocationURL string
	}
)

// NewRepository discovers and verifies an HTTPS issuer without disabling TLS checks.
func NewRepository(ctx context.Context, opts Opts, client *http.Client) (*Repository, error) {
	issuer, err := url.Parse(opts.Issuer)
	if err != nil || issuer.Scheme != "https" || issuer.Host == "" {
		return nil, fmt.Errorf(
			"OIDC issuer must be an HTTPS URL: %w",
			url.InvalidHostError(opts.Issuer),
		)
	}

	provider, err := oidc.NewProvider(oidc.ClientContext(ctx, client), opts.Issuer)
	if err != nil {
		return nil, fmt.Errorf("discover OIDC provider: %w", err)
	}

	var metadata struct {
		RevocationEndpoint string `json:"revocation_endpoint"`
	}

	err = provider.Claims(&metadata)
	if err != nil {
		return nil, fmt.Errorf("decode provider metadata: %w", err)
	}

	endpoint := provider.Endpoint()
	endpoint.AuthStyle = oauth2.AuthStyleInParams

	return &Repository{
		provider: provider,
		verifier: provider.Verifier(&oidc.Config{
			ClientID:                   opts.ClientID,
			SupportedSigningAlgs:       []string{"RS256"},
			SkipClientIDCheck:          false,
			SkipExpiryCheck:            false,
			SkipIssuerCheck:            false,
			Now:                        time.Now,
			InsecureSkipSignatureCheck: false,
		}),
		oauth: oauth2.Config{
			ClientID:     opts.ClientID,
			ClientSecret: opts.ClientSecret,
			Endpoint:     endpoint,
			RedirectURL:  opts.RedirectURL,
			Scopes: []string{
				oidc.ScopeOpenID,
				"profile",
				"email",
				"offline_access",
				"groups",
				"logseq",
			},
		},
		client:        client,
		revocationURL: metadata.RevocationEndpoint,
	}, nil
}
