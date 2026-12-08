package profile

// PrepareKeyServiceQuery retains the first local encryption marker across logins and devices.
// Seed is a random local encryption value, never an identity-provider credential.
type PrepareKeyServiceQuery struct {
	UserID string
	Seed   string
}
