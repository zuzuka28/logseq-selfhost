// Package pluginasset downloads web plugin resources over a restricted HTTPS transport.
package pluginasset

import "net/http"

// HTTPClient is the external HTTP boundary consumed by the repository.
type HTTPClient interface {
	Do(request *http.Request) (*http.Response, error)
}

// Repository performs bounded resource downloads with an injected client.
type Repository struct{ client HTTPClient }

// NewRepository constructs the remote resource adapter.
func NewRepository(client HTTPClient) *Repository { return &Repository{client: client} }
