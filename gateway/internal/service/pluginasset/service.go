// Package pluginasset authorizes persistent plugin resources independently of browser cookies.
package pluginasset

import "sync"

// Service binds asset-only grants to valid sessions and immutable user identities.
type Service struct {
	repository Repository
	files      FileRepository
	mutex      sync.Mutex
	grants     GrantRepository
	session    SessionService
}

// NewService constructs the plugin resource service.
func NewService(
	repository Repository,
	files FileRepository,
	grants GrantRepository,
	session SessionService,
) *Service {
	return &Service{
		repository: repository, files: files, mutex: sync.Mutex{}, grants: grants, session: session,
	}
}
