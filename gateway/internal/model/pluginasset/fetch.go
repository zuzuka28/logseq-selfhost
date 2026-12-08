package pluginasset

type (
	// FetchServiceQuery identifies a resource through an opaque session-bound grant.
	FetchServiceQuery struct {
		Grant   string
		URL     string
		Version string
	}
	// FetchRepositoryQuery scopes a remote resource to a verified user.
	FetchRepositoryQuery struct {
		UserID  string
		URL     string
		Version string
	}
)
