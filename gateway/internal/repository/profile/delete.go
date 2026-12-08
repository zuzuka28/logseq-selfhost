package profile

import (
	"context"
	"errors"
	"fmt"
	"os"

	modelprofile "github.com/zuzuka28/logseq-selfhost/gateway/internal/model/profile"
)

// Delete removes a record idempotently.
func (r *Repository) Delete(ctx context.Context, cmd modelprofile.DeleteRepositoryCommand) error {
	err := ctx.Err()
	if err != nil {
		return fmt.Errorf("delete profile context: %w", err)
	}

	r.mutex.Lock()
	defer r.mutex.Unlock()

	err = os.Remove(r.path(cmd.Address))
	if err != nil && !errors.Is(err, os.ErrNotExist) {
		return fmt.Errorf("remove profile record: %w", err)
	}

	return nil
}
