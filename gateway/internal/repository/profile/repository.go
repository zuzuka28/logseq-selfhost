// Package profile stores a tenant's versioned plugin profile in SQLite.
package profile

import (
	"context"
	"database/sql"
	"fmt"
	"path/filepath"
)

// Repository owns one long-lived connection pool for the tenant profile.
type Repository struct {
	database *sql.DB
}

// NewRepository opens the tenant database and imports legacy files once.
func NewRepository(ctx context.Context, directory, userID string) (*Repository, error) {
	database, err := openDatabase(ctx, directory)
	if err != nil {
		return nil, err
	}

	legacy := filepath.Join(directory, "users", digest(userID))

	err = applyTransaction(ctx, database, func(transaction *sql.Tx) error {
		return migrate(ctx, transaction, legacy)
	})
	if err != nil {
		_ = database.Close()
		return nil, fmt.Errorf("import legacy profile: %w", err)
	}

	return &Repository{database: database}, nil
}

// Close releases the connection pool after request handlers have stopped.
func (r *Repository) Close() error {
	err := r.database.Close()
	if err != nil {
		return fmt.Errorf("close profile database: %w", err)
	}

	return nil
}
