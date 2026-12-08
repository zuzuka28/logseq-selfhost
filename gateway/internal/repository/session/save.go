package session

import (
	"context"
	"crypto/rand"
	"encoding/json"
	"fmt"
	"os"

	modelsession "github.com/zuzuka28/logseq-selfhost/gateway/internal/model/session"
)

// Save atomically replaces an encrypted session without persisting its cookie handle.
func (r *Repository) Save(ctx context.Context, cmd modelsession.SaveRepositoryCommand) error {
	err := ctx.Err()
	if err != nil {
		return fmt.Errorf("save session context: %w", err)
	}

	r.mutex.Lock()
	defer r.mutex.Unlock()

	data, err := json.Marshal(mapRecord(cmd.Session))
	if err != nil {
		return fmt.Errorf("encode session: %w", err)
	}

	nonce := make([]byte, r.cipher.NonceSize())

	_, err = rand.Read(nonce)
	if err != nil {
		return fmt.Errorf("generate session nonce: %w", err)
	}

	path := r.path(cmd.ID)
	sealed := r.cipher.Seal(nonce, nonce, data, []byte(path))

	file, err := os.CreateTemp(r.directory, ".session-*")
	if err != nil {
		return fmt.Errorf("create temporary session: %w", err)
	}

	defer func() { _ = os.Remove(file.Name()) }()

	_, err = file.Write(sealed)
	if err != nil {
		_ = file.Close()
		return fmt.Errorf("write session: %w", err)
	}

	err = file.Sync()
	if err != nil {
		_ = file.Close()
		return fmt.Errorf("sync session: %w", err)
	}

	err = file.Close()
	if err != nil {
		return fmt.Errorf("close session: %w", err)
	}

	err = os.Rename(file.Name(), path)
	if err != nil {
		return fmt.Errorf("replace session: %w", err)
	}

	return nil
}
