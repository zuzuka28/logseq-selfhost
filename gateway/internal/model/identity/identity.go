// Package identity defines the verified owner of an isolated Logseq tenant.
package identity

import (
	"errors"
	"fmt"

	"github.com/google/uuid"
)

// ErrDenied identifies an unauthenticated or unauthorized identity.
var ErrDenied = errors.New("access denied")

type (
	// Identity is derived only from verified identity-provider claims.
	Identity struct {
		Subject       string
		UserID        string
		Username      string
		Email         string
		EmailVerified bool
	}
	// Policy binds a tenant to exactly one immutable user UUID.
	Policy struct {
		UserID string
	}
)

// Validate requires one canonical, nonzero owner UUID.
func (p Policy) Validate() error {
	id, err := uuid.Parse(p.UserID)
	if err != nil || id == uuid.Nil || id.String() != p.UserID {
		return fmt.Errorf("tenant requires one canonical user UUID: %w", ErrDenied)
	}

	return nil
}

// Authorize permits only the verified tenant owner.
func (p Policy) Authorize(actor Identity) error {
	if actor.Subject == "" || actor.UserID != p.UserID || p.Validate() != nil {
		return ErrDenied
	}

	return nil
}
