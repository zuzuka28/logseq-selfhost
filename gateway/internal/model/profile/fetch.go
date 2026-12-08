package profile

// FetchServiceQuery identifies one user-owned document.
type FetchServiceQuery struct{ Address Address }

// FetchRepositoryQuery is the normalized persistence contract.
type FetchRepositoryQuery FetchServiceQuery
