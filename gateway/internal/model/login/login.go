// Package login defines the authorization-code flow contracts.
package login

import (
	"time"

	modelidentity "github.com/zuzuka28/logseq-selfhost/gateway/internal/model/identity"
)

type (
	// Pending binds the browser callback to the original authorization request.
	Pending struct {
		State     string
		Nonce     string
		Verifier  string
		ExpiresAt time.Time
	}
	// Result contains a verified identity and its refresh credential.
	Result struct {
		Identity     modelidentity.Identity
		RefreshToken string
		RefreshAt    time.Time
	}
)
