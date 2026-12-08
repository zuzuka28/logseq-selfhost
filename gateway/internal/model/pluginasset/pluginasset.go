// Package pluginasset defines persistent plugin resources and their scoped access grants.
package pluginasset

import "errors"

// ErrInvalid identifies an invalid or unsafe plugin resource address.
var (
	ErrInvalid = errors.New("invalid plugin resource")
	// ErrNotFound identifies an uncached resource.
	ErrNotFound = errors.New("plugin file not found")
)

type (
	// Asset is a server-cached resource, independent of browser storage.
	Asset struct {
		Data        []byte
		ContentType string
	}
)
