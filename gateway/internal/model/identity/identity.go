// Package identity defines the immutable identity used by Logseq tenant policy.
package identity

import (
	"errors"
	"fmt"
	"slices"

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
		Groups        []string
	}
	// Policy describes the authorization boundary of one tenant.
	Policy struct {
		Type    string
		UserIDs []string
		Groups  []string
	}
)

// Validate rejects policies that could accidentally make a tenant public.
func (p Policy) Validate() error {
	switch p.Type {
	case "personal":
		if len(p.UserIDs) != 1 || len(p.Groups) != 0 {
			return fmt.Errorf("personal policy requires exactly one user UUID: %w", ErrDenied)
		}

		_, err := uuid.Parse(p.UserIDs[0])
		if err != nil {
			return fmt.Errorf("parse personal user UUID: %w", err)
		}

	case "shared":
		if len(p.Groups) == 0 || len(p.UserIDs) != 0 || slices.Contains(p.Groups, "") {
			return fmt.Errorf("shared policy requires named groups: %w", ErrDenied)
		}

	default:
		return fmt.Errorf("unknown tenant type: %w", ErrDenied)
	}

	return nil
}

// Authorize checks an immutable user UUID or explicitly configured group names.
func (p Policy) Authorize(actor Identity) error {
	id, err := uuid.Parse(actor.UserID)
	if err != nil || actor.Subject == "" || id == uuid.Nil {
		return ErrDenied
	}

	if p.Type == "personal" && len(p.UserIDs) == 1 && p.UserIDs[0] == id.String() {
		return nil
	}

	if p.Type == "shared" && slices.ContainsFunc(p.Groups, func(group string) bool {
		return slices.Contains(actor.Groups, group)
	}) {
		return nil
	}

	return ErrDenied
}
