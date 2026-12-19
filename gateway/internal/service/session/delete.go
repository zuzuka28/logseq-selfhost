package session

import (
	"context"
	"fmt"

	modellogin "github.com/zuzuka28/logseq-selfhost/gateway/internal/model/login"
	modelsession "github.com/zuzuka28/logseq-selfhost/gateway/internal/model/session"
)

// Delete revokes local access before attempting identity-provider revocation.
func (s *Service) Delete(ctx context.Context, cmd modelsession.DeleteServiceCommand) error {
	s.mutex.Lock()
	defer s.mutex.Unlock()

	current, fetchErr := s.repository.Fetch(ctx, modelsession.FetchRepositoryQuery(cmd))

	err := s.repository.Delete(ctx, modelsession.DeleteRepositoryCommand(cmd))
	if err != nil {
		return fmt.Errorf("delete browser session: %w", err)
	}

	if fetchErr == nil {
		// Local revocation must still succeed if the provider is unavailable.
		_ = s.provider.Revoke(
			ctx,
			modellogin.RevokeRepositoryCommand{RefreshToken: current.RefreshToken},
		)
	}

	return nil
}
