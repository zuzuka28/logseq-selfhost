// Package request carries browser request metadata within the web surface.
package request

import (
	"context"
	"net/http"

	modelsession "github.com/zuzuka28/logseq-selfhost/gateway/internal/model/session"
)

const (
	// SessionCookie identifies an authenticated browser session.
	SessionCookie = "__Host-logseq"
	// LoginCookie binds an OIDC callback to its initiating browser.
	LoginCookie = "__Host-logseq-login"
)

// Metadata contains transport credentials and the verified browser session.
type Metadata struct {
	ID         string
	PendingID  string
	Session    *modelsession.Session
	AssetQuery string
	Request    *http.Request
}

type contextKey struct{}

// With attaches verified request metadata to the caller's context.
func With(ctx context.Context, metadata Metadata) context.Context {
	return context.WithValue(ctx, contextKey{}, metadata)
}

// From returns metadata attached by the request middleware.
func From(ctx context.Context) Metadata {
	metadata, _ := ctx.Value(contextKey{}).(Metadata)
	return metadata
}
