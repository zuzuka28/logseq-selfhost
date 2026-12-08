package pluginfile

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"os"

	modelasset "github.com/zuzuka28/logseq-selfhost/gateway/internal/model/pluginasset"
)

// Fetch reads an atomically committed resource without contacting the source.
func (r *Repository) Fetch(
	ctx context.Context,
	qry modelasset.FetchRepositoryQuery,
) (*modelasset.Asset, error) {
	err := ctx.Err()
	if err != nil {
		return nil, fmt.Errorf("fetch plugin file context: %w", err)
	}

	data, err := os.ReadFile(r.path(qry))
	if errors.Is(err, os.ErrNotExist) {
		return nil, modelasset.ErrNotFound
	}

	if err != nil {
		return nil, fmt.Errorf("read plugin file: %w", err)
	}

	var stored record

	err = json.Unmarshal(data, &stored)
	if err != nil {
		return nil, fmt.Errorf("decode plugin file: %w", err)
	}

	return &modelasset.Asset{Data: stored.Data, ContentType: stored.ContentType}, nil
}
