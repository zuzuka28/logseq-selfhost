// Package pluginfile persists complete user-scoped plugin resources on the tenant volume.
package pluginfile

import (
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"os"
	"path/filepath"

	modelasset "github.com/zuzuka28/logseq-selfhost/gateway/internal/model/pluginasset"
)

// Repository owns the persistent resource cache.
type Repository struct{ directory string }

// NewRepository creates a private directory included in tenant backups.
func NewRepository(directory string) (*Repository, error) {
	err := os.MkdirAll(directory, 0o700)
	if err != nil {
		return nil, fmt.Errorf("create plugin cache: %w", err)
	}

	return &Repository{directory: directory}, nil
}

func (r *Repository) path(qry modelasset.FetchRepositoryQuery) string {
	user := sha256.Sum256([]byte(qry.UserID))
	key := sha256.Sum256([]byte(qry.URL + "#" + qry.Version))

	return filepath.Join(r.directory, hex.EncodeToString(user[:]), hex.EncodeToString(key[:])+".asset")
}
