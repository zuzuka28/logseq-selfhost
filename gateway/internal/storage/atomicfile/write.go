// Package atomicfile commits private files durably without exposing partial writes.
package atomicfile

import (
	"fmt"
	"os"
	"path/filepath"
)

// Write atomically replaces a mode-0600 file and fsyncs both its data and directory.
func Write(filename string, data []byte) error {
	directory := filepath.Dir(filename)

	err := os.MkdirAll(directory, 0o700)
	if err != nil {
		return fmt.Errorf("create private directory: %w", err)
	}

	file, err := os.CreateTemp(directory, ".pending-*")
	if err != nil {
		return fmt.Errorf("create atomic file: %w", err)
	}

	defer func() { _ = os.Remove(file.Name()) }()

	_, err = file.Write(data)
	if err != nil {
		_ = file.Close()
		return fmt.Errorf("write atomic file: %w", err)
	}

	err = file.Sync()
	closeErr := file.Close()

	if err != nil {
		return fmt.Errorf("sync atomic file: %w", err)
	}

	if closeErr != nil {
		return fmt.Errorf("close atomic file: %w", closeErr)
	}

	err = os.Rename(file.Name(), filename)
	if err != nil {
		return fmt.Errorf("replace atomic file: %w", err)
	}

	handle, err := os.Open(directory)
	if err != nil {
		return fmt.Errorf("open atomic directory: %w", err)
	}

	defer func() { _ = handle.Close() }()

	err = handle.Sync()
	if err != nil {
		return fmt.Errorf("sync atomic directory: %w", err)
	}

	return nil
}
