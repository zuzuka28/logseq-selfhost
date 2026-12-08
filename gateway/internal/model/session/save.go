package session

// SaveRepositoryCommand persists an authenticated session.
type SaveRepositoryCommand struct {
	ID      string
	Session Session
}
