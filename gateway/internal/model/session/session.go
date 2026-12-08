// Package session defines persisted sessions without storage or HTTP types.
package session

import (
	"errors"
	"time"

	modelidentity "github.com/zuzuka28/logseq-selfhost/gateway/internal/model/identity"
)

// ErrNotFound means the session is missing, revoked or expired.
var ErrNotFound = errors.New("session not found")

// Session contains an authenticated identity and server-side refresh credential.
type Session struct {
	Identity     modelidentity.Identity
	RefreshToken string
	LocalKey     string
	RefreshAt    time.Time
	ExpiresAt    time.Time
}
