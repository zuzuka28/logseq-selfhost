package profile

import (
	"context"
	"database/sql"
	"fmt"

	modelprofile "github.com/zuzuka28/logseq-selfhost/gateway/internal/model/profile"
)

// Pull replays the immutable journal; revisions and tombstones are never compacted.
func (r *Repository) Pull(
	ctx context.Context,
	qry modelprofile.PullRepositoryQuery,
) (*modelprofile.PullResponse, error) {
	var response *modelprofile.PullResponse

	err := r.transaction(ctx, func(transaction *sql.Tx) error {
		result, pullErr := pullChanges(ctx, transaction, qry)
		response = result

		return pullErr
	})
	if err != nil {
		return nil, err
	}

	return response, nil
}

func pullChanges(
	ctx context.Context,
	transaction *sql.Tx,
	qry modelprofile.PullRepositoryQuery,
) (*modelprofile.PullResponse, error) {
	err := validateStoredCursor(ctx, transaction, qry.Cursor)
	if err != nil {
		return nil, err
	}

	changes, err := fetchChanges(ctx, transaction, qry)
	if err != nil {
		return nil, err
	}

	return preparePullResponse(qry, changes), nil
}

func validateStoredCursor(ctx context.Context, transaction *sql.Tx, cursor int) error {
	var maximum int

	err := transaction.QueryRowContext(ctx, "SELECT COALESCE(MAX(revision),0) FROM changes").Scan(&maximum)
	if err != nil {
		return fmt.Errorf("read profile cursor: %w", err)
	}

	if cursor > maximum {
		return modelprofile.ErrInvalid
	}

	return nil
}

func fetchChanges(
	ctx context.Context,
	transaction *sql.Tx,
	qry modelprofile.PullRepositoryQuery,
) ([]modelprofile.Change, error) {
	const query = `SELECT revision,category,key,data,deleted FROM changes
 WHERE revision>? ORDER BY revision LIMIT ?`

	rows, err := transaction.QueryContext(ctx, query, qry.Cursor, qry.Limit+1)
	if err != nil {
		return nil, fmt.Errorf("pull profile journal: %w", err)
	}
	defer rows.Close()

	return scanChanges(rows)
}

func scanChanges(rows *sql.Rows) ([]modelprofile.Change, error) {
	changes := make([]modelprofile.Change, 0)

	for rows.Next() {
		var change modelprofile.Change

		err := rows.Scan(&change.Revision, &change.Category, &change.Key, &change.Data, &change.Deleted)
		if err != nil {
			return nil, fmt.Errorf("read profile change: %w", err)
		}

		changes = append(changes, change)
	}

	err := rows.Err()
	if err != nil {
		return nil, fmt.Errorf("iterate profile changes: %w", err)
	}

	return changes, nil
}

func preparePullResponse(
	qry modelprofile.PullRepositoryQuery,
	changes []modelprofile.Change,
) *modelprofile.PullResponse {
	response := &modelprofile.PullResponse{
		Cursor: qry.Cursor, Changes: changes, More: len(changes) > qry.Limit,
	}
	if response.More {
		response.Changes = changes[:qry.Limit]
	}

	if len(response.Changes) > 0 {
		response.Cursor = response.Changes[len(response.Changes)-1].Revision
	}

	return response
}
