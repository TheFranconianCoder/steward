// Package atomicfile provides crash-safe replacement for small user files.
package atomicfile

import (
	"os"
	"path/filepath"
)

// Write replaces path atomically without exposing a partially written file.
func Write(path string, data []byte, mode os.FileMode) error {
	dir := filepath.Dir(path)
	if err := os.MkdirAll(dir, 0o700); err != nil {
		return err
	}
	tmp, err := os.CreateTemp(dir, ".steward-*")
	if err != nil {
		return err
	}
	tmpName := tmp.Name()
	//nolint:errcheck // best-effort cleanup of a temp file
	defer func() { _ = os.Remove(tmpName) }()
	if err := tmp.Chmod(mode); err != nil {
		//nolint:errcheck // already handling a write or chmod failure
		_ = tmp.Close()

		return err
	}
	if _, err := tmp.Write(data); err != nil {
		//nolint:errcheck // already handling a write or chmod failure
		_ = tmp.Close()

		return err
	}
	if err := tmp.Close(); err != nil {
		return err
	}

	return os.Rename(tmpName, path)
}
