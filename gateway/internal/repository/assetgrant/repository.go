// Package assetgrant seals session handles into asset-only grants without exposing cookies.
package assetgrant

import (
	"context"
	"crypto/aes"
	"crypto/cipher"
	"crypto/rand"
	"encoding/base64"
	"fmt"

	modelidentity "github.com/zuzuka28/logseq-selfhost/gateway/internal/model/identity"
)

// Repository authenticates encrypted grants with a purpose-specific associated value.
type Repository struct{ cipher cipher.AEAD }

// NewRepository creates a grant cipher from the tenant's session secret.
func NewRepository(secret []byte) (*Repository, error) {
	block, err := aes.NewCipher(secret)
	if err != nil {
		return nil, fmt.Errorf("create asset grant cipher: %w", err)
	}

	aead, err := cipher.NewGCM(block)
	if err != nil {
		return nil, fmt.Errorf("create asset grant authentication: %w", err)
	}

	return &Repository{cipher: aead}, nil
}

// Seal issues an asset-only opaque grant; the browser cannot extract the session handle.
func (r *Repository) Seal(ctx context.Context, sessionID string) (string, error) {
	err := ctx.Err()
	if err != nil {
		return "", fmt.Errorf("seal grant context: %w", err)
	}

	nonce := make([]byte, r.cipher.NonceSize())

	_, err = rand.Read(nonce)
	if err != nil {
		return "", fmt.Errorf("generate asset grant nonce: %w", err)
	}

	sealed := r.cipher.Seal(nonce, nonce, []byte(sessionID), []byte("logseq-plugin-assets"))

	return base64.RawURLEncoding.EncodeToString(sealed), nil
}

// Open authenticates the grant before revealing its server-side session handle.
func (r *Repository) Open(ctx context.Context, grant string) (string, error) {
	err := ctx.Err()
	if err != nil {
		return "", fmt.Errorf("open grant context: %w", err)
	}

	sealed, err := base64.RawURLEncoding.DecodeString(grant)
	if err != nil || len(sealed) < r.cipher.NonceSize() {
		return "", modelidentity.ErrDenied
	}

	nonce := sealed[:r.cipher.NonceSize()]

	plain, err := r.cipher.Open(nil, nonce, sealed[r.cipher.NonceSize():], []byte("logseq-plugin-assets"))
	if err != nil {
		return "", modelidentity.ErrDenied
	}

	return string(plain), nil
}
