package profile

type (
	// Operation is a conditional, idempotent replacement of one profile document.
	Operation struct {
		ID           string
		Category     Category
		Key          string
		BaseRevision int
		Data         []byte
		Deleted      bool
	}
	// Change is an immutable document revision, including deletion tombstones.
	Change struct {
		Revision int
		Category Category
		Key      string
		Data     []byte
		Deleted  bool
	}
	// PushServiceCommand carries a bounded batch for the tenant profile.
	PushServiceCommand struct {
		Operations []Operation
	}
	// PushRepositoryCommand is the normalized synchronization batch.
	PushRepositoryCommand PushServiceCommand
	// OperationResult acknowledges an operation or returns its conflicting revision.
	OperationResult struct {
		ID       string
		Conflict bool
		Change   Change
	}
	// PushResponse preserves one result per input operation in input order.
	PushResponse struct{ Results []OperationResult }
)
