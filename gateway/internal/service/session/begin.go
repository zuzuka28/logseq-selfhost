package session

import (
	"context"
	"fmt"
	"time"

	modellogin "github.com/zuzuka28/logseq-selfhost/gateway/internal/model/login"
)

// Begin creates a short-lived browser-bound login with PKCE and nonce.
func (s *Service) Begin(
	ctx context.Context,
	_ modellogin.BeginServiceCommand,
) (*modellogin.BeginResponse, error) {
	pending, err := s.preparePending()
	if err != nil {
		return nil, fmt.Errorf("prepare pending login: %w", err)
	}

	location, err := s.provider.Begin(ctx, modellogin.BeginRepositoryCommand{Pending: *pending})
	if err != nil {
		return nil, fmt.Errorf("begin provider login: %w", err)
	}

	id, err := s.savePending(*pending)
	if err != nil {
		return nil, fmt.Errorf("save pending login: %w", err)
	}

	return &modellogin.BeginResponse{URL: location, ID: id}, nil
}

func (s *Service) preparePending() (*modellogin.Pending, error) {
	state, err := randomHandle()
	if err != nil {
		return nil, err
	}

	nonce, err := randomHandle()
	if err != nil {
		return nil, err
	}

	verifier, err := randomHandle()
	if err != nil {
		return nil, err
	}

	return &modellogin.Pending{State: state, Nonce: nonce, Verifier: verifier,
		ExpiresAt: s.clock().Add(10 * time.Minute)}, nil
}

func (s *Service) savePending(pending modellogin.Pending) (string, error) {
	id, err := randomHandle()
	if err != nil {
		return "", err
	}

	s.mutex.Lock()
	defer s.mutex.Unlock()

	for key, item := range s.pending {
		if !s.clock().Before(item.ExpiresAt) {
			delete(s.pending, key)
		}
	}

	if len(s.pending) >= 1000 {
		return "", fmt.Errorf("too many pending logins: %w", errCapacity)
	}

	s.pending[id] = pending

	return id, nil
}
