// Package bridge signs tenant-scoped credentials compatible with the unmodified sync server.
package bridge

import (
	"crypto/rand"
	"crypto/rsa"
	"crypto/x509"
	"encoding/base64"
	"encoding/pem"
	"fmt"
	"math/big"
	"os"
	"path/filepath"
	"time"
)

// Repository owns one tenant's stable RSA signing key.
type Repository struct {
	key      *rsa.PrivateKey
	localKey string
	tenantID string
	issuer   string
	clock    func() time.Time
}

// NewRepository creates or loads a private key from a non-public data directory.
func NewRepository(
	directory, tenantID, issuer string,
	clock func() time.Time,
) (*Repository, error) {
	err := os.MkdirAll(directory, 0o700)
	if err != nil {
		return nil, fmt.Errorf("create bridge directory: %w", err)
	}

	key, err := loadOrCreateKey(filepath.Join(directory, "bridge-key.pem"))
	if err != nil {
		return nil, fmt.Errorf("load bridge key: %w", err)
	}

	localKey, err := loadOrCreateLocalKey(directory)
	if err != nil {
		return nil, fmt.Errorf("load encryption marker: %w", err)
	}

	return &Repository{key: key, localKey: localKey, tenantID: tenantID, issuer: issuer, clock: clock}, nil
}

func loadOrCreateKey(path string) (*rsa.PrivateKey, error) {
	data, err := os.ReadFile(path)
	if os.IsNotExist(err) {
		key, generateErr := rsa.GenerateKey(rand.Reader, 2048)
		if generateErr != nil {
			return nil, fmt.Errorf("generate bridge key: %w", generateErr)
		}

		file, openErr := os.OpenFile(path, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0o600)
		if openErr != nil {
			return nil, fmt.Errorf("create bridge key: %w", openErr)
		}

		data = pem.EncodeToMemory(
			&pem.Block{
				Headers: nil,
				Type:    "RSA PRIVATE KEY",
				Bytes:   x509.MarshalPKCS1PrivateKey(key),
			},
		)
		_, writeErr := file.Write(data)
		closeErr := file.Close()

		if writeErr != nil {
			return nil, fmt.Errorf("write bridge key: %w", writeErr)
		}

		if closeErr != nil {
			return nil, fmt.Errorf("close bridge key: %w", closeErr)
		}

		return key, nil
	}

	if err != nil {
		return nil, fmt.Errorf("read bridge key: %w", err)
	}

	block, _ := pem.Decode(data)
	if block == nil {
		return nil, fmt.Errorf("decode bridge PEM: %w", os.ErrInvalid)
	}

	key, err := x509.ParsePKCS1PrivateKey(block.Bytes)
	if err != nil {
		return nil, fmt.Errorf("parse bridge RSA key: %w", err)
	}

	return key, nil
}

// Keys returns only the public key in JSON Web Key Set form.
func (r *Repository) Keys() map[string]any {
	return map[string]any{
		"keys": []map[string]string{{"kty": "RSA", "kid": r.tenantID, "use": "sig", "alg": "RS256",
			"n": base64.RawURLEncoding.EncodeToString(r.key.N.Bytes()),
			"e": base64.RawURLEncoding.EncodeToString(big.NewInt(int64(r.key.E)).Bytes())}},
	}
}
