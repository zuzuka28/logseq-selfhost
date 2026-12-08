package profile

import (
	"context"
	"database/sql"
	"errors"
	"fmt"

	modelprofile "github.com/zuzuka28/logseq-selfhost/gateway/internal/model/profile"
)

func current(
	ctx context.Context,
	transaction *sql.Tx,
	category modelprofile.Category,
	key string,
) (modelprofile.Change, error) {
	const query = "SELECT revision,data,deleted FROM documents WHERE category=? AND key=?"

	change := modelprofile.Change{Category: category, Key: key, Revision: 0, Data: nil, Deleted: true}

	err := transaction.QueryRowContext(ctx, query, category, key).
		Scan(&change.Revision, &change.Data, &change.Deleted)
	if errors.Is(err, sql.ErrNoRows) {
		return change, nil
	}

	if err != nil {
		return change, fmt.Errorf("read profile revision: %w", err)
	}

	return change, nil
}

func replace(
	ctx context.Context,
	transaction *sql.Tx,
	change modelprofile.Change,
) (modelprofile.Change, error) {
	revision, err := appendRevision(ctx, transaction, change)
	if err != nil {
		return change, err
	}

	replacement := change
	replacement.Revision = revision

	err = replaceDocument(ctx, transaction, replacement)
	if err != nil {
		return change, err
	}

	return replacement, nil
}

func appendRevision(ctx context.Context, transaction *sql.Tx, change modelprofile.Change) (int, error) {
	// The private encryption marker never enters the public change stream.
	if change.Key == "__sync_key" {
		return 0, nil
	}

	const query = "INSERT INTO changes(category,key,data,deleted) VALUES(?,?,?,?)"

	result, err := transaction.ExecContext(ctx, query,
		change.Category, change.Key, change.Data, change.Deleted)
	if err != nil {
		return 0, fmt.Errorf("append profile revision: %w", err)
	}

	revision, err := result.LastInsertId()
	if err != nil {
		return 0, fmt.Errorf("read profile revision ID: %w", err)
	}

	return int(revision), nil
}

func replaceDocument(ctx context.Context, transaction *sql.Tx, change modelprofile.Change) error {
	const query = `INSERT INTO documents(category,key,data,deleted,revision) VALUES(?,?,?,?,?)
 ON CONFLICT(category,key) DO UPDATE SET
 data=excluded.data, deleted=excluded.deleted, revision=excluded.revision`

	_, err := transaction.ExecContext(ctx, query,
		change.Category, change.Key, change.Data, change.Deleted, change.Revision)
	if err != nil {
		return fmt.Errorf("replace profile revision: %w", err)
	}

	return nil
}
