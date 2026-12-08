package profile

import (
	"context"
	"crypto/sha256"
	"database/sql"
	_ "embed"
	"encoding/hex"
	"fmt"
	"os"
	"path/filepath"

	// Register the pure-Go SQLite database/sql driver for private profile databases.
	_ "modernc.org/sqlite"
)

//go:embed schema.sql
var schema string

func (r *Repository) transaction(ctx context.Context, apply func(*sql.Tx) error) error {
	return applyTransaction(ctx, r.database, apply)
}

func openDatabase(ctx context.Context, directory string) (*sql.DB, error) {
	path, err := prepareDatabaseFile(directory)
	if err != nil {
		return nil, err
	}

	database, err := sql.Open("sqlite", path+"?_busy_timeout=10000&_synchronous=FULL&_txlock=immediate")
	if err != nil {
		return nil, fmt.Errorf("open profile database: %w", err)
	}

	database.SetMaxOpenConns(1)
	database.SetMaxIdleConns(1)

	_, err = database.ExecContext(ctx, schema)
	if err != nil {
		_ = database.Close()
		return nil, fmt.Errorf("initialize profile database: %w", err)
	}

	return database, nil
}

func prepareDatabaseFile(directory string) (string, error) {
	err := os.MkdirAll(directory, 0o700)
	if err != nil {
		return "", fmt.Errorf("create profile directory: %w", err)
	}

	path := filepath.Join(directory, "profile.sqlite")

	file, err := os.OpenFile(path, os.O_CREATE|os.O_RDWR, 0o600)
	if err != nil {
		return "", fmt.Errorf("create profile database: %w", err)
	}

	err = file.Close()
	if err != nil {
		return "", fmt.Errorf("close profile file: %w", err)
	}

	return path, nil
}

func applyTransaction(
	ctx context.Context,
	database *sql.DB,
	apply func(*sql.Tx) error,
) error {
	transaction, err := database.BeginTx(ctx, nil)
	if err != nil {
		return fmt.Errorf("begin profile transaction: %w", err)
	}
	defer func() { _ = transaction.Rollback() }()

	err = apply(transaction)
	if err != nil {
		return err
	}

	err = transaction.Commit()
	if err != nil {
		return fmt.Errorf("commit profile transaction: %w", err)
	}

	return nil
}

func digest(value string) string {
	sum := sha256.Sum256([]byte(value))
	return hex.EncodeToString(sum[:])
}
