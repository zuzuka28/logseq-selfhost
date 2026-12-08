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
	address := modelprofile.Address{UserID: qry.UserID, Category: modelprofile.Preferences, Key: syncKey}

	err := validateAddress(address)
	if err != nil {
		return "", err
	}

	s.keyMutex.Lock()
	defer s.keyMutex.Unlock()

	document, err := s.repository.Fetch(ctx, modelprofile.FetchRepositoryQuery{Address: address})
	if errors.Is(err, modelprofile.ErrNotFound) {
		if len(qry.Seed) < 32 {
			return "", modelprofile.ErrInvalid
		}

		data, marshalErr := json.Marshal(map[string]string{"value": qry.Seed})
		if marshalErr != nil {
			return "", fmt.Errorf("encode user encryption marker: %w", marshalErr)
		}

		err = s.repository.Save(ctx, modelprofile.SaveRepositoryCommand{Address: address, Data: data})
		if err != nil {
			return "", fmt.Errorf("persist user encryption marker: %w", err)
		}

		return qry.Seed, nil
	}

	if err != nil {
		return "", fmt.Errorf("fetch user encryption marker: %w", err)
	}

	var stored struct {
		Value string `json:"value"`
	}

	err = json.Unmarshal(document.Data, &stored)
	if err != nil {
		return "", fmt.Errorf("decode user encryption marker: %w", err)
	}

	if len(stored.Value) < 32 {
		return "", modelprofile.ErrInvalid
	}

	return stored.Value, nil
}
