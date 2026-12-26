// first_file: A note to yourself (one possible solution)

package firstfile

import (
	"errors"
	"io/fs"
	"os"
)

// SaveNote replaces the note. Notes are private: only the owner may read them.
func SaveNote(path, text string) error {
	return os.WriteFile(path, []byte(text), 0o600)
}

// LoadNote reads the note. No file simply means no note yet: that is "" and no
// error. Every other problem is an error.
func LoadNote(path string) (string, error) {
	data, err := os.ReadFile(path)
	if errors.Is(err, fs.ErrNotExist) {
		return "", nil
	}
	return string(data), err
}

// DeleteNote removes the note. Deleting a note that isn't there is fine.
func DeleteNote(path string) error {
	err := os.Remove(path)
	if errors.Is(err, fs.ErrNotExist) {
		return nil
	}
	return err
}
