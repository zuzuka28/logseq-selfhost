package profile

import (
	"context"
	"database/sql"

	modelprofile "github.com/zuzuka28/logseq-selfhost/gateway/internal/model/profile"
)

// Save persists an internal service document, including the private encryption marker.
func (r *Repository) Save(ctx context.Context, cmd modelprofile.SaveRepositoryCommand) error {
	change := modelprofile.Change{
		Category: cmd.Address.Category, Key: cmd.Address.Key, Data: cmd.Data, Deleted: false, Revision: 0,
	}

	return r.transaction(ctx, func(transaction *sql.Tx) error {
		_, err := replace(ctx, transaction, change)
		return err
	})
}
