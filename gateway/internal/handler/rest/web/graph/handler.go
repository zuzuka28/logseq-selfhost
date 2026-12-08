// Package graph handles authenticated access to the native graph sync backend.
package graph

import (
	"context"
	"fmt"
	"log/slog"
	"net/http"

	"github.com/zuzuka28/logseq-selfhost/gateway/internal/handler/rest/web/request"
	"github.com/zuzuka28/logseq-selfhost/gateway/internal/handler/rest/web/upstream"
	modelidentity "github.com/zuzuka28/logseq-selfhost/gateway/internal/model/identity"
	modelsession "github.com/zuzuka28/logseq-selfhost/gateway/internal/model/session"
)

// TokenRepository issues tenant-scoped graph credentials.
type TokenRepository interface {
	Sign(ctx context.Context, qry modelsession.SignRepositoryQuery) (string, error)
}

// Handler forwards native graph operations with verified bridge credentials.
type Handler struct {
	http.Handler
}

// NewHandler prepares the native graph backend with per-request signing.
func NewHandler(opts upstream.Opts, token TokenRepository, logger *slog.Logger) (*Handler, error) {
	proxy, err := upstream.NewHandler(opts, signer(token), logger)
	if err != nil {
		return nil, fmt.Errorf("initialize graph proxy: %w", err)
	}

	return &Handler{Handler: proxy}, nil
}

func signer(token TokenRepository) upstream.Authorize {
	return func(ctx context.Context) (string, error) {
		current := request.From(ctx).Session
		if current == nil {
			return "", modelidentity.ErrDenied
		}

		credential, err := token.Sign(ctx, modelsession.SignRepositoryQuery{Session: *current})
		if err != nil {
			return "", fmt.Errorf("sign graph credentials: %w", err)
		}

		return credential, nil
	}
}
