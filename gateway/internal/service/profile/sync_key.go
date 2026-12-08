package profile

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"

	modelprofile "github.com/zuzuka28/logseq-selfhost/gateway/internal/model/profile"
)

const syncKey = "__sync_key"

// PrepareKey preserves the same user encryption marker after logout and on another device.
func (s *Service) PrepareKey(ctx context.Context, qry modelprofile.PrepareKeyServiceQuery) (string, error) {
	s.keyMutex.Lock()
	defer s.keyMutex.Unlock()

	document, err := s.repository.Fetch(ctx, modelprofile.FetchRepositoryQuery{
		Address: modelprofile.Address{Category: modelprofile.Preferences, Key: syncKey},
	})
	if errors.Is(err, modelprofile.ErrNotFound) {
		return s.createKey(ctx, qry.Seed)
	}

	if err != nil {
		return "", fmt.Errorf("fetch user encryption marker: %w", err)
	}

	return decodeKey(document.Data)
}

func (s *Service) createKey(ctx context.Context, seed string) (string, error) {
	if len(seed) < 32 {
		return "", modelprofile.ErrInvalid
	}

	data, err := json.Marshal(map[string]string{"value": seed})
	if err != nil {
		return "", fmt.Errorf("encode user encryption marker: %w", err)
	}

	err = s.repository.Save(ctx, modelprofile.SaveRepositoryCommand{
		Address: modelprofile.Address{Category: modelprofile.Preferences, Key: syncKey}, Data: data,
	})
	if err != nil {
		return "", fmt.Errorf("persist user encryption marker: %w", err)
	}

	return seed, nil
}

func decodeKey(data []byte) (string, error) {
	var stored struct {
		Value string `json:"value"`
	}

	err := json.Unmarshal(data, &stored)
	if err != nil {
		return "", fmt.Errorf("decode user encryption marker: %w", err)
	}

	if len(stored.Value) < 32 {
		return "", modelprofile.ErrInvalid
	}

	return stored.Value, nil
}
