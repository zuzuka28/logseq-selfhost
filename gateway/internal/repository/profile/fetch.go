package profile

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"os"

	modelprofile "github.com/zuzuka28/logseq-selfhost/gateway/internal/model/profile"
)

// Fetch reads a previously committed document.
func (r *Repository) Fetch(
	ctx context.Context,
	qry modelprofile.FetchRepositoryQuery,
) (*modelprofile.Document, error) {
	err := ctx.Err()
	if err != nil {
		return nil, fmt.Errorf("fetch profile context: %w", err)
	}

	r.mutex.Lock()
	defer r.mutex.Unlock()

	data, err := os.ReadFile(r.path(qry.Address))
	if errors.Is(err, os.ErrNotExist) {
		return nil, modelprofile.ErrNotFound
	}

	if err != nil {
		return nil, fmt.Errorf("read profile record: %w", err)
	}

	var item record

	err = json.Unmarshal(data, &item)
	if err != nil {
		return nil, fmt.Errorf("decode profile record: %w", err)
	}

	return &modelprofile.Document{Key: item.Key, Data: item.Data}, nil
}
