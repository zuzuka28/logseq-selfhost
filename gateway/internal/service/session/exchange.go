package session

import (
	"context"
	"crypto/subtle"
	"fmt"
	"time"

	modelidentity "github.com/zuzuka28/logseq-selfhost/gateway/internal/model/identity"
	modellogin "github.com/zuzuka28/logseq-selfhost/gateway/internal/model/login"
	modelsession "github.com/zuzuka28/logseq-selfhost/gateway/internal/model/session"
)

// Exchange consumes a pending login once and authorizes the verified identity.
func (s *Service) Exchange(
	ctx context.Context,
	cmd modellogin.ExchangeServiceCommand,
) (*modellogin.ExchangeResponse, error) {
	pending, err := s.consumePending(cmd)
	if err != nil {
		return nil, fmt.Errorf("validate pending login: %w", err)
	}

	result, err := s.provider.Exchange(
		ctx,
		modellogin.ExchangeRepositoryCommand{Pending: *pending, Code: cmd.Code},
	)
	if err != nil {
		return nil, fmt.Errorf("exchange login code: %w", err)
	}

	err = s.policy.Authorize(result.Identity)
	if err != nil {
		return nil, fmt.Errorf("authorize tenant login: %w", err)
	}

	if result.RefreshToken == "" {
		return nil, fmt.Errorf("missing refresh credential: %w", modelidentity.ErrDenied)
	}

	return s.createSession(ctx, result)
}

func (s *Service) consumePending(
	cmd modellogin.ExchangeServiceCommand,
) (*modellogin.Pending, error) {
	s.mutex.Lock()
	defer s.mutex.Unlock()

	pending, ok := s.pending[cmd.ID]
	delete(s.pending, cmd.ID)

	if !ok || !s.clock().Before(pending.ExpiresAt) || cmd.Code == "" ||
		subtle.ConstantTimeCompare([]byte(pending.State), []byte(cmd.State)) != 1 {
		return nil, modelidentity.ErrDenied
	}

	return &pending, nil
}

func (s *Service) createSession(
	ctx context.Context,
	result *modellogin.Result,
) (*modellogin.ExchangeResponse, error) {
	id, err := randomHandle()
	if err != nil {
		return nil, err
	}

	localKey, err := randomHandle()
	if err != nil {
		return nil, err
	}

	cmd := modelsession.SaveRepositoryCommand{ID: id, Session: modelsession.Session{
		Identity: result.Identity, RefreshToken: result.RefreshToken, LocalKey: localKey,
		RefreshAt: result.RefreshAt, ExpiresAt: s.clock().Add(8 * time.Hour)}}

	err = s.repository.Save(ctx, cmd)
	if err != nil {
		return nil, fmt.Errorf("persist login session: %w", err)
	}

	return &modellogin.ExchangeResponse{ID: id}, nil
}
