package pluginasset

import (
	"context"
	"fmt"

	modelsession "github.com/zuzuka28/logseq-selfhost/gateway/internal/model/session"
)

// Grant creates a resource-only capability for an already authenticated session.
func (s *Service) Grant(ctx context.Context, sessionID string) (string, error) {
	_, err := s.session.Fetch(ctx, modelsession.FetchServiceQuery{ID: sessionID})
	if err != nil {
		return "", fmt.Errorf("authorize asset grant: %w", err)
	}

	grant, err := s.grants.Seal(ctx, sessionID)
	if err != nil {
		return "", fmt.Errorf("seal asset grant: %w", err)
	}

	return grant, nil
}
