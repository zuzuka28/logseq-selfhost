// Package profile validates access to persistent per-user plugin data.
package profile

import (
	"fmt"
	"sync"
	"unicode/utf8"

	"github.com/google/uuid"
	modelprofile "github.com/zuzuka28/logseq-selfhost/gateway/internal/model/profile"
)

// Service validates document addresses before delegating persistence.
type Service struct {
	repository Repository
	keyMutex   sync.Mutex
}

// NewService constructs the user profile service.
func NewService(repository Repository) *Service {
	return &Service{repository: repository, keyMutex: sync.Mutex{}}
}

func validateAddress(address modelprofile.Address) error {
	id, err := uuid.Parse(address.UserID)
	if err != nil || id == uuid.Nil || id.String() != address.UserID {
		return fmt.Errorf("user identity: %w", modelprofile.ErrInvalid)
	}

	switch address.Category {
	case modelprofile.Installed, modelprofile.Settings, modelprofile.Preferences, modelprofile.Storage:
	default:
		return fmt.Errorf("profile category: %w", modelprofile.ErrInvalid)
	}

	if address.Key == "" || len(address.Key) > 1024 || !utf8.ValidString(address.Key) {
		return fmt.Errorf("profile key: %w", modelprofile.ErrInvalid)
	}

	return nil
}
