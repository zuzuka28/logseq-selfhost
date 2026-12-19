package login

type (
	// RefreshRepositoryCommand binds refresh to the original subject.
	RefreshRepositoryCommand struct {
		RefreshToken string
		Subject      string
	}
	// RevokeRepositoryCommand revokes an identity-provider refresh token.
	RevokeRepositoryCommand struct{ RefreshToken string }
)
