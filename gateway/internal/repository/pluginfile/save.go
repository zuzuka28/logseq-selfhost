package pluginfile

import (
	"context"
	"encoding/json"
	"fmt"

	modelasset "github.com/zuzuka28/logseq-selfhost/gateway/internal/model/pluginasset"
	"github.com/zuzuka28/logseq-selfhost/gateway/internal/storage/atomicfile"
)

// Save commits a complete private record using a durable atomic replacement.
func (r *Repository) Save(ctx context.Context, cmd modelasset.SaveRepositoryCommand) error {
	err := ctx.Err()
	if err != nil {
		return fmt.Errorf("save pluginfile context: %w", err)
	}

	data, err := json.Marshal(record{Data: cmd.Asset.Data, ContentType: cmd.Asset.ContentType})
	if err != nil {
		return fmt.Errorf("encode pluginfile record: %w", err)
	}

	err = atomicfile.Write(r.path(cmd.Query), data)
	if err != nil {
		return fmt.Errorf("commit pluginfile record: %w", err)
	}

	return nil
}
