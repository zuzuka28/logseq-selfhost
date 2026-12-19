package login

type (
	// BeginServiceCommand starts a login bound to one browser.
	BeginServiceCommand struct{}
	// BeginRepositoryCommand supplies a state, nonce and PKCE verifier.
	BeginRepositoryCommand struct{ Pending Pending }
	// BeginResponse is a redirect URL and an opaque login handle.
	BeginResponse struct {
		URL string
		ID  string
	}
)
