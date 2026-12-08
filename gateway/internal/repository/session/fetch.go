package session

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"os"

	modelsession "github.com/zuzuka28/logseq-selfhost/gateway/internal/model/session"
)

// Fetch decrypts a record; expiration remains a service decision.
func (r *Repository) Fetch(
	ctx context.Context,
	qry modelsession.FetchRepositoryQuery,
) (*modelsession.Session, error) {
	err := ctx.Err()
	if err != nil {
		return nil, fmt.Errorf("fetch session context: %w", err)
	}

	if qry.ID == "" {
		return nil, modelsession.ErrNotFound
	}

	r.mutex.Lock()
	defer r.mutex.Unlock()

	path := r.path(qry.ID)

	sealed, err := os.ReadFile(path)
	if errors.Is(err, os.ErrNotExist) {
		return nil, modelsession.ErrNotFound
	}

	if err != nil {
		return nil, fmt.Errorf("read session: %w", err)
	}

	if len(sealed) < r.cipher.NonceSize() {
		return nil, modelsession.ErrNotFound
	}

	nonce := sealed[:r.cipher.NonceSize()]

	data, err := r.cipher.Open(nil, nonce, sealed[r.cipher.NonceSize():], []byte(path))
	if err != nil {
		return nil, fmt.Errorf("decrypt session: %w", err)
	}

	var session record

	err = json.Unmarshal(data, &session)
	if err != nil {
		return nil, fmt.Errorf("decode session: %w", err)
	}

	return session.session(), nil
}
