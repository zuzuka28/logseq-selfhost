// Package session persists authenticated encrypted session records on a local volume.
package session

import (
	"crypto/aes"
	"crypto/cipher"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"os"
	"path/filepath"
	"sync"
)

// Repository owns one tenant's encrypted records and atomic file operations.
type Repository struct {
	directory string
	cipher    cipher.AEAD
	mutex     sync.Mutex
}

// NewRepository creates a session store using a 256-bit encryption key.
func NewRepository(directory string, secret []byte) (*Repository, error) {
	block, err := aes.NewCipher(secret)
	if err != nil {
		return nil, fmt.Errorf("create session cipher: %w", err)
	}

	if len(secret) != 32 {
		return nil, fmt.Errorf("session key length: %w", os.ErrInvalid)
	}

	aead, err := cipher.NewGCM(block)
	if err != nil {
		return nil, fmt.Errorf("create authenticated cipher: %w", err)
	}

	err = os.MkdirAll(directory, 0o700)
	if err != nil {
		return nil, fmt.Errorf("create session directory: %w", err)
	}

	return &Repository{directory: directory, cipher: aead, mutex: sync.Mutex{}}, nil
}

func (r *Repository) path(id string) string {
	hash := sha256.Sum256([]byte(id))
	return filepath.Join(r.directory, hex.EncodeToString(hash[:])+".session")
}
