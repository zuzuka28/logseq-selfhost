package session

import (
	"context"
	"crypto/rand"
	"encoding/json"
	"fmt"

	modelsession "github.com/zuzuka28/logseq-selfhost/gateway/internal/model/session"
	"github.com/zuzuka28/logseq-selfhost/gateway/internal/storage/atomicfile"
)

// Save atomically replaces an encrypted session without persisting its cookie handle.
func (r *Repository) Save(ctx context.Context, cmd modelsession.SaveRepositoryCommand) error {
	err := ctx.Err()
	if err != nil {
		return fmt.Errorf("save session context: %w", err)
	}

	r.mutex.Lock()
	defer r.mutex.Unlock()

	path := r.path(cmd.ID)

	sealed, err := r.sealSession(path, cmd.Session)
	if err != nil {
		return err
	}

	err = atomicfile.Write(path, sealed)
	if err != nil {
		return fmt.Errorf("persist session: %w", err)
	}

	return nil
}

func (r *Repository) sealSession(path string, session modelsession.Session) ([]byte, error) {
	data, err := json.Marshal(mapRecord(session))
	if err != nil {
		return nil, fmt.Errorf("encode session: %w", err)
	}

	nonce := make([]byte, r.cipher.NonceSize())

	_, err = rand.Read(nonce)
	if err != nil {
		return nil, fmt.Errorf("generate session nonce: %w", err)
	}

	return r.cipher.Seal(nonce, nonce, data, []byte(path)), nil
}
