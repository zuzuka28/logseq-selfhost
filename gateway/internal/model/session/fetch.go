package session

type (
	// FetchServiceQuery supplies an opaque cookie handle.
	FetchServiceQuery struct{ ID string }
	// FetchRepositoryQuery supplies a hashed-record lookup handle.
	FetchRepositoryQuery struct{ ID string }
)
