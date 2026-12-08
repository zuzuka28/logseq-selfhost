package login

type (
	// ExchangeServiceCommand finishes a callback with its browser-bound handle.
	ExchangeServiceCommand struct {
		ID    string
		State string
		Code  string
	}
	// ExchangeRepositoryCommand exchanges an authorization code with PKCE.
	ExchangeRepositoryCommand struct {
		Pending Pending
		Code    string
	}
	// ExchangeResponse contains the newly issued opaque session handle.
	ExchangeResponse struct{ ID string }
)
