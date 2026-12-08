package profile

type (
	// PullServiceQuery preserves an optional limit; supplied limits must be 1..500.
	PullServiceQuery struct {
		Cursor int
		Limit  *int
	}
	// PullRepositoryQuery contains normalized cursor pagination.
	PullRepositoryQuery struct {
		Cursor int
		Limit  int
	}
	// PullResponse advances only through returned changes. An empty page keeps Cursor.
	PullResponse struct {
		Cursor  int
		Changes []Change
		More    bool
	}
)
