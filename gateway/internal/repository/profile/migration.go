package profile

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"

	modelprofile "github.com/zuzuka28/logseq-selfhost/gateway/internal/model/profile"
)

func migrate(ctx context.Context, transaction *sql.Tx, directory string) error {
	complete, err := hasLegacyMigration(ctx, transaction)
	if err != nil || complete {
		return err
	}

	err = importLegacyCollections(ctx, transaction, directory)
	if err != nil {
		return err
	}

	_, err = transaction.ExecContext(ctx, "INSERT INTO migrations(name) VALUES('legacy-json')")
	if err != nil {
		return fmt.Errorf("record profile migration: %w", err)
	}

	return nil
}

func hasLegacyMigration(ctx context.Context, transaction *sql.Tx) (bool, error) {
	var name string

	const query = "SELECT name FROM migrations WHERE name='legacy-json'"

	err := transaction.QueryRowContext(ctx, query).Scan(&name)
	if errors.Is(err, sql.ErrNoRows) {
		return false, nil
	}

	if err != nil {
		return false, fmt.Errorf("read profile migration: %w", err)
	}

	return true, nil
}

func importLegacyCollections(ctx context.Context, transaction *sql.Tx, directory string) error {
	categories := []modelprofile.Category{
		modelprofile.Installed, modelprofile.Settings, modelprofile.Preferences, modelprofile.Storage,
	}
	for _, category := range categories {
		err := importLegacyCollection(ctx, transaction, directory, category)
		if err != nil {
			return err
		}
	}

	return nil
}

func importLegacyCollection(
	ctx context.Context,
	transaction *sql.Tx,
	directory string,
	category modelprofile.Category,
) error {
	paths, err := filepath.Glob(filepath.Join(directory, digest(string(category)), "*.json"))
	if err != nil {
		return fmt.Errorf("list legacy profiles: %w", err)
	}

	for _, path := range paths {
		change, readErr := readLegacyDocument(path, category)
		if readErr != nil {
			return readErr
		}

		_, err = replace(ctx, transaction, change)
		if err != nil {
			return err
		}
	}

	return nil
}

func readLegacyDocument(path string, category modelprofile.Category) (modelprofile.Change, error) {
	change := modelprofile.Change{Revision: 0, Category: category, Key: "", Data: nil, Deleted: false}

	data, err := os.ReadFile(path)
	if err != nil {
		return change, fmt.Errorf("read legacy profile: %w", err)
	}

	var item record

	err = json.Unmarshal(data, &item)
	if err != nil {
		return change, fmt.Errorf("decode legacy profile: %w", err)
	}

	change.Key = item.Key
	change.Data = item.Data

	return change, nil
}
