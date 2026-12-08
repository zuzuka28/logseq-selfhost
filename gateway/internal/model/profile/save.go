package profile

// SaveRepositoryCommand persists an internal service document atomically.
type SaveRepositoryCommand struct {
	Address Address
	Data    []byte
}
