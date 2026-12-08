package session

type (
	// DeleteServiceCommand revokes a browser session.
	DeleteServiceCommand struct{ ID string }
	// DeleteRepositoryCommand removes a persisted session.
	DeleteRepositoryCommand struct{ ID string }
)
