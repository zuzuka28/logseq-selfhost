package profile

// SaveServiceCommand atomically replaces one user-owned JSON object.
type SaveServiceCommand struct {
	Address Address
	Data    []byte
}

// SaveRepositoryCommand is the normalized persistence contract.
type SaveRepositoryCommand SaveServiceCommand
