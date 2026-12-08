package profile

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"

	modelprofile "github.com/zuzuka28/logseq-selfhost/gateway/internal/model/profile"
)

// Search reads a collection while excluding incomplete temporary writes.
func (r *Repository) Search(
	ctx context.Context,
	qry modelprofile.SearchRepositoryQuery,
) ([]modelprofile.Document, error) {
	err := ctx.Err()
	if err != nil {
		return nil, fmt.Errorf("search profile context: %w", err)
	}

	r.mutex.Lock()
	defer r.mutex.Unlock()

	directory := filepath.Dir(r.path(modelprofile.Address{
		UserID: qry.UserID, Category: qry.Category, Key: "all",
	}))

	paths, err := filepath.Glob(filepath.Join(directory, "*.json"))
	if err != nil {
		return nil, fmt.Errorf("list profile collection: %w", err)
	}

	documents := make([]modelprofile.Document, 0, len(paths))
	for _, path := range paths {
		data, readErr := os.ReadFile(path)
		if readErr != nil {
			return nil, fmt.Errorf("read profile item: %w", readErr)
		}

		var item record

		err = json.Unmarshal(data, &item)
		if err != nil {
			return nil, fmt.Errorf("decode profile item: %w", err)
		}

		documents = append(documents, modelprofile.Document{Key: item.Key, Data: item.Data})
	}

	return documents, nil
}
