package profile

import (
	"context"
	"encoding/json"
	"fmt"

	modelprofile "github.com/zuzuka28/logseq-selfhost/gateway/internal/model/profile"
	"github.com/zuzuka28/logseq-selfhost/gateway/internal/storage/atomicfile"
)

// Save commits a complete private record using a durable atomic replacement.
func (r *Repository) Save(ctx context.Context, cmd modelprofile.SaveRepositoryCommand) error {
	err := ctx.Err()
	if err != nil {
		return fmt.Errorf("save profile context: %w", err)
	}

	r.mutex.Lock()
	defer r.mutex.Unlock()

	data, err := json.Marshal(record{Key: cmd.Address.Key, Data: cmd.Data})
	if err != nil {
		return fmt.Errorf("encode profile record: %w", err)
	}

	err = atomicfile.Write(r.path(cmd.Address), data)
	if err != nil {
		return fmt.Errorf("commit profile record: %w", err)
	}

	return nil
}
