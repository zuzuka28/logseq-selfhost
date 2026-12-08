package pluginasset

// SaveRepositoryCommand commits a resource downloaded for a verified user.
type SaveRepositoryCommand struct {
	Query FetchRepositoryQuery
	Asset Asset
}
