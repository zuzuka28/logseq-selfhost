// Package session handles browser authentication and account operations.
package session

// Opts defines the account destinations shown to a browser.
type Opts struct {
	TenantID string
}

// Dependencies contains the operations consumed by the session controller.
type Dependencies struct {
	Session     Service
	Token       TokenRepository
	Connections ConnectionCloser
}

// Handler maps authentication and account requests to session operations.
type Handler struct {
	session     Service
	token       TokenRepository
	connections ConnectionCloser
	opts        Opts
}

// NewHandler assembles the session controller.
func NewHandler(opts Opts, dependencies Dependencies) *Handler {
	return &Handler{
		session: dependencies.Session, token: dependencies.Token,
		connections: dependencies.Connections, opts: opts,
	}
}
