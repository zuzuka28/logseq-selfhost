package profile

import (
	"context"
	"database/sql"
	modelprofile "github.com/zuzuka28/logseq-selfhost/gateway/internal/model/profile"
)

// Fetch reads a previously committed document.
func (r *Repository) Fetch(
	ctx context.Context,
	qry modelprofile.FetchRepositoryQuery,
) (*modelprofile.Document, error) {
	var document *modelprofile.Document

	err := r.transaction(ctx, func(tx *sql.Tx) error {
		change, err := current(ctx, tx, qry.Address.Category, qry.Address.Key)
		if err != nil {
			return err
		}

		if change.Deleted {
			return modelprofile.ErrNotFound
		}

		document = &modelprofile.Document{Key: change.Key, Data: change.Data}

		return nil
	})

	return document, err
}
