package profile

// DeleteServiceCommand removes one user-owned document.
type DeleteServiceCommand struct{ Address Address }

// DeleteRepositoryCommand is the normalized persistence contract.
type DeleteRepositoryCommand DeleteServiceCommand
