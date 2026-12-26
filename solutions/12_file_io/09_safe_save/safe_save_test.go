package safesave

import (
	"errors"
	"io"
	"os"
	"path/filepath"
	"testing"
)

func setup(t *testing.T) string {
	t.Helper()
	path := filepath.Join(t.TempDir(), "config.json")
	if err := os.WriteFile(path, []byte("old"), 0o644); err != nil {
		t.Fatal(err)
	}
	return path
}

func expect(t *testing.T, path, want string) {
	t.Helper()
	if data, err := os.ReadFile(path); string(data) != want {
		t.Errorf("the file contains %q (%v), want %q", data, err, want)
	}
	entries, _ := os.ReadDir(filepath.Dir(path))
	if len(entries) != 1 {
		t.Errorf("there are %d files in the folder, want only config.json: %v", len(entries), entries)
	}
}

func TestSave(t *testing.T) {
	path := setup(t)
	err := Save(path, func(w io.Writer) error {
		io.WriteString(w, "brand ")
		if data, _ := os.ReadFile(path); string(data) != "old" {
			t.Errorf("in the middle of saving, others see %q instead of the old file", data)
		}
		_, err := io.WriteString(w, "new")
		return err
	})
	if err != nil {
		t.Fatal(err)
	}
	expect(t, path, "brand new")
}

func TestSaveNewFile(t *testing.T) {
	path := filepath.Join(t.TempDir(), "new.json")
	err := Save(path, func(w io.Writer) error { _, err := io.WriteString(w, "first"); return err })
	if err != nil {
		t.Fatal(err)
	}
	expect(t, path, "first")
}

func TestFailureKeepsTheOldFile(t *testing.T) {
	path := setup(t)
	boom := errors.New("power cut")
	err := Save(path, func(w io.Writer) error {
		io.WriteString(w, "hal")
		return boom
	})
	if !errors.Is(err, boom) {
		t.Errorf("Save returned %v, want the error of write", err)
	}
	expect(t, path, "old")
}
