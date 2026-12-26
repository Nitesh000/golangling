// path_escape: Bug hunt: escape from the upload folder
//
// A website lets people store files, and they choose the names. It works. It
// also hands your passwords to anybody who asks for "../../etc/passwd". This is
// called path traversal, and it is one of the most common security holes.
//
// YOUR TASK: make sure nobody gets out of the folder, neither with "..", nor
// with an absolute path, nor through a symbolic link. Go has a type for this.
//
// Check it:  go run . check path_escape
// Stuck?     go run . hint path_escape

package pathescape

import (
	"os"
	"path/filepath"
)

type Store struct{ Dir string }

// Read returns an uploaded file.
func (s Store) Read(name string) ([]byte, error) {
	return os.ReadFile(filepath.Join(s.Dir, name))
}

// Save stores a file. The name may contain folders, which are created.
func (s Store) Save(name string, data []byte) error {
	path := filepath.Join(s.Dir, name)
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return err
	}
	return os.WriteFile(path, data, 0o644)
}
