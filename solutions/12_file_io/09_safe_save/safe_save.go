// safe_save: Never half a file (one possible solution)

package safesave

import (
	"io"
	"os"
	"path/filepath"
)

// Save lets write produce the new content of the file at path. If anything goes
// wrong, the old file stays as it was and no other files are left behind.
func Save(path string, write func(w io.Writer) error) error {
	tmp, err := os.CreateTemp(filepath.Dir(path), ".tmp-*")
	if err != nil {
		return err
	}
	defer os.Remove(tmp.Name()) // does nothing after a successful rename

	if err := write(tmp); err != nil {
		tmp.Close()
		return err
	}
	if err := tmp.Sync(); err != nil {
		tmp.Close()
		return err
	}
	if err := tmp.Close(); err != nil {
		return err
	}
	return os.Rename(tmp.Name(), path)
}
