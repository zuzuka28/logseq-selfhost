// Package session owns login, tenant policy and session revocation.
package session

import (
	"crypto/rand"
	"encoding/base64"
	"fmt"
	"sync"
	"time"

	modelidentity "github.com/zuzuka28/logseq-selfhost/gateway/internal/model/identity"
	modellogin "github.com/zuzuka28/logseq-selfhost/gateway/internal/model/login"
)

// Service serializes refresh-token rotation and applies the tenant policy.
type Service struct {
	repository Repository
	provider   IdentityProvider
	policy     modelidentity.Policy
	clock      func() time.Time
	mutex      sync.Mutex
	pending    map[string]modellogin.Pending
}

// NewService validates a deny-by-default tenant boundary.
func NewService(
	repository Repository,
	provider IdentityProvider,
	policy modelidentity.Policy,
	clock func() time.Time,
) (*Service, error) {
	err := policy.Validate()
	if err != nil {
		return nil, fmt.Errorf("validate tenant policy: %w", err)
	}

	return &Service{repository: repository, provider: provider, policy: policy,
		clock: clock, mutex: sync.Mutex{}, pending: make(map[string]modellogin.Pending)}, nil
}

func randomHandle() (string, error) {
	data := make([]byte, 32)

	_, err := rand.Read(data)
	if err != nil {
		return "", fmt.Errorf("generate opaque handle: %w", err)
	}

	return base64.RawURLEncoding.EncodeToString(data), nil
}
