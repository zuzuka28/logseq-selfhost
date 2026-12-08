// Package profile defines persistent user data within one tenant.
package profile

import "errors"

var (
	// ErrNotFound identifies an absent profile document.
	ErrNotFound = errors.New("profile document not found")
	// ErrInvalid identifies an invalid profile address or document.
	ErrInvalid = errors.New("invalid profile document")
)

type (
	// Category identifies one supported plugin data collection.
	Category string
	// Address scopes a document to an authenticated immutable user UUID.
	Address struct {
		UserID   string
		Category Category
		Key      string
	}
	// Document stores an opaque JSON object owned by a user.
	Document struct {
		Key  string
		Data []byte
	}
)

const (
	// Installed stores installed web plugin descriptors.
	Installed Category = "installed"
	// Settings stores plugin settings and layouts.
	Settings Category = "settings"
	// Preferences stores plugin system preferences.
	Preferences Category = "preferences"
	// Storage stores plugin-owned user files.
	Storage Category = "storage"
)
