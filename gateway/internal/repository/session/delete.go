package session

import (
	"context"
	"errors"
	"fmt"
	"os"

	modelsession "github.com/zuzuka28/logseq-selfhost/gateway/internal/model/session"
)

// Delete idempotently revokes a persisted session.
func (r *Repository) Delete(ctx context.Context, cmd modelsession.DeleteRepositoryCommand) error {
	err := ctx.Err()
	if err != nil {
		return fmt.Errorf("delete session context: %w", err)
	}

	r.mutex.Lock()
	defer r.mutex.Unlock()

	err = os.Remove(r.path(cmd.ID))
	if err != nil && !errors.Is(err, os.ErrNotExist) {
		return fmt.Errorf("remove session: %w", err)
	}

	return nil
}
