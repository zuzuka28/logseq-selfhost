package bridge

import (
	"crypto/rand"
	"encoding/base64"
	"fmt"
	"os"
	"path/filepath"

	"github.com/zuzuka28/logseq-selfhost/gateway/internal/storage/atomicfile"
)

// LocalKey returns the stable marker expected by Logseq's native encryption flow.
// It is never accepted as an authentication credential.
func (r *Repository) LocalKey() string { return r.localKey }

func loadOrCreateLocalKey(directory string) (string, error) {
	filename := filepath.Join(directory, "sync-key")

	data, err := os.ReadFile(filename)
	if os.IsNotExist(err) {
		value := make([]byte, 32)

		_, err = rand.Read(value)
		if err != nil {
			return "", fmt.Errorf("generate encryption marker: %w", err)
		}

		data = []byte(base64.RawURLEncoding.EncodeToString(value))

		err = atomicfile.Write(filename, data)
		if err != nil {
			return "", fmt.Errorf("save encryption marker: %w", err)
		}
	} else if err != nil {
		return "", fmt.Errorf("read encryption marker: %w", err)
	}

	value, err := base64.RawURLEncoding.DecodeString(string(data))
	if err != nil || len(value) != 32 {
		return "", fmt.Errorf("invalid encryption marker: %w", os.ErrInvalid)
	}

	return string(data), nil
}
