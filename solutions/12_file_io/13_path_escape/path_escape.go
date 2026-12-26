// path_escape: Bug hunt: escape from the upload folder (one possible solution)

package pathescape

import (
	"os"
	"path/filepath"
)

type Store struct{ Dir string }

// Read returns an uploaded file.
func (s Store) Read(name string) ([]byte, error) {
	root, err := os.OpenRoot(s.Dir)
	if err != nil {
		return nil, err
	}
	defer root.Close()
	return root.ReadFile(name)
}

// Save stores a file. The name may contain folders, which are created.
func (s Store) Save(name string, data []byte) error {
	root, err := os.OpenRoot(s.Dir)
	if err != nil {
		return err
	}
	defer root.Close()
	if err := root.MkdirAll(filepath.Dir(name), 0o755); err != nil {
		return err
	}
	return root.WriteFile(name, data, 0o644)
}
