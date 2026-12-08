package profile

// SearchServiceQuery identifies a user's collection.
type SearchServiceQuery struct {
	UserID   string
	Category Category
}

// SearchRepositoryQuery is the normalized persistence contract.
type SearchRepositoryQuery SearchServiceQuery
