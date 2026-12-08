package session

import (
	"context"
	"errors"
	"fmt"

	modelidentity "github.com/zuzuka28/logseq-selfhost/gateway/internal/model/identity"
	modellogin "github.com/zuzuka28/logseq-selfhost/gateway/internal/model/login"
	modelsession "github.com/zuzuka28/logseq-selfhost/gateway/internal/model/session"
)

// Fetch authorizes every request and refreshes claims at most five minutes apart.
func (s *Service) Fetch(
	ctx context.Context,
	qry modelsession.FetchServiceQuery,
) (*modelsession.Session, error) {
	s.mutex.Lock()
	defer s.mutex.Unlock()

	current, err := s.repository.Fetch(ctx, modelsession.FetchRepositoryQuery(qry))
	if err != nil {
		return nil, fmt.Errorf("fetch browser session: %w", err)
	}

	if !s.clock().Before(current.ExpiresAt) {
		return nil, modelsession.ErrNotFound
	}

	if !s.clock().Before(current.RefreshAt) {
		current, err = s.refreshSession(ctx, qry.ID, current)
		if err != nil {
			return nil, fmt.Errorf("refresh browser session: %w", err)
		}
	}

	err = s.policy.Authorize(current.Identity)
	if err != nil {
		return nil, fmt.Errorf("authorize tenant request: %w", err)
	}

	return current, nil
}

func (s *Service) refreshSession(
	ctx context.Context,
	id string,
	current *modelsession.Session,
) (*modelsession.Session, error) {
	result, err := s.provider.Refresh(ctx, modellogin.RefreshRepositoryCommand{
		RefreshToken: current.RefreshToken, Subject: current.Identity.Subject})
	if err != nil {
		if errors.Is(err, modelidentity.ErrDenied) {
			_ = s.repository.Delete(ctx, modelsession.DeleteRepositoryCommand{ID: id})
		}

		return nil, fmt.Errorf("refresh identity claims: %w", err)
	}

	if result.Identity.UserID != current.Identity.UserID ||
		result.Identity.Subject != current.Identity.Subject {
		return nil, modelidentity.ErrDenied
	}

	err = s.policy.Authorize(result.Identity)
	if err != nil {
		_ = s.repository.Delete(ctx, modelsession.DeleteRepositoryCommand{ID: id})
		return nil, fmt.Errorf("authorize refreshed identity: %w", err)
	}

	updated := *current
	updated.Identity = result.Identity
	updated.RefreshToken = result.RefreshToken

	updated.RefreshAt = result.RefreshAt

	err = s.repository.Save(ctx, modelsession.SaveRepositoryCommand{ID: id, Session: updated})
	if err != nil {
		return nil, fmt.Errorf("persist rotated refresh credential: %w", err)
	}

	return &updated, nil
}
