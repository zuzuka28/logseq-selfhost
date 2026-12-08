// Package profile stores user profile documents atomically on the tenant volume.
package profile

import (
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"os"
	"path/filepath"
	"sync"

	modelprofile "github.com/zuzuka28/logseq-selfhost/gateway/internal/model/profile"
)

// Repository serializes local file operations for one process.
type Repository struct {
	directory string
	mutex     sync.Mutex
}

// NewRepository creates a private directory included in tenant backups.
func NewRepository(directory string) (*Repository, error) {
	err := os.MkdirAll(directory, 0o700)
	if err != nil {
		return nil, fmt.Errorf("create profile root: %w", err)
	}

	return &Repository{directory: directory, mutex: sync.Mutex{}}, nil
}

func (r *Repository) path(address modelprofile.Address) string {
	user := sha256.Sum256([]byte(address.UserID))
	key := sha256.Sum256([]byte(address.Key))
	category := sha256.Sum256([]byte(address.Category))

	return filepath.Join(
		r.directory, hex.EncodeToString(user[:]), hex.EncodeToString(category[:]),
		hex.EncodeToString(key[:])+".json",
	)
}
