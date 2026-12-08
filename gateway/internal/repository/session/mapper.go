package session

import (
	"time"

	modelidentity "github.com/zuzuka28/logseq-selfhost/gateway/internal/model/identity"
	modelsession "github.com/zuzuka28/logseq-selfhost/gateway/internal/model/session"
)

// record is private to the encrypted storage format.
type record struct {
	Subject       string    `json:"subject"`
	UserID        string    `json:"user_id"`
	Username      string    `json:"username"`
	Email         string    `json:"email"`
	EmailVerified bool      `json:"email_verified"`
	Groups        []string  `json:"groups"`
	Credential    string    `json:"credential"`
	LocalKey      string    `json:"local_key"`
	RefreshAt     time.Time `json:"refresh_at"`
	ExpiresAt     time.Time `json:"expires_at"`
}

func mapRecord(current modelsession.Session) record {
	return record{Subject: current.Identity.Subject, UserID: current.Identity.UserID,
		Username: current.Identity.Username, Email: current.Identity.Email,
		EmailVerified: current.Identity.EmailVerified, Groups: current.Identity.Groups,
		Credential: current.RefreshToken, LocalKey: current.LocalKey,
		RefreshAt: current.RefreshAt, ExpiresAt: current.ExpiresAt}
}

func (r record) session() *modelsession.Session {
	return &modelsession.Session{
		Identity: modelidentity.Identity{Subject: r.Subject, UserID: r.UserID,
			Username: r.Username, Email: r.Email, EmailVerified: r.EmailVerified, Groups: r.Groups},
		RefreshToken: r.Credential,
		LocalKey:     r.LocalKey,
		RefreshAt:    r.RefreshAt,
		ExpiresAt:    r.ExpiresAt,
	}
}
