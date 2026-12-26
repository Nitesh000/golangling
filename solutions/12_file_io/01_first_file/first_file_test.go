package firstfile

import (
	"os"
	"path/filepath"
	"runtime"
	"testing"
)

func TestSaveAndLoad(t *testing.T) {
	path := filepath.Join(t.TempDir(), "note.txt")
	for _, text := range []string{"buy carrots\nand a shovel", "done"} {
		if err := SaveNote(path, text); err != nil {
			t.Fatal(err)
		}
		if got, err := LoadNote(path); got != text || err != nil {
			t.Errorf("after SaveNote(%q), LoadNote = %q, %v", text, got, err)
		}
	}
}

func TestPrivate(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("Windows has no such permissions")
	}
	path := filepath.Join(t.TempDir(), "note.txt")
	if err := SaveNote(path, "secret"); err != nil {
		t.Fatal(err)
	}
	info, err := os.Stat(path)
	if err != nil {
		t.Fatalf("SaveNote returned no error, but there is no file: %v", err)
	}
	if got := info.Mode().Perm(); got != 0o600 {
		t.Errorf("the permissions are %#o, want 0600", got)
	}
}

func TestNoNoteYet(t *testing.T) {
	if got, err := LoadNote(filepath.Join(t.TempDir(), "nothing.txt")); got != "" || err != nil {
		t.Errorf("LoadNote without a file = %q, %v, want an empty note and no error", got, err)
	}
}

func TestRealProblems(t *testing.T) {
	dir := t.TempDir()
	if _, err := LoadNote(dir); err == nil {
		t.Error("LoadNote on a folder returned no error")
	}
	if err := SaveNote(filepath.Join(dir, "no", "such", "folder.txt"), "x"); err == nil {
		t.Error("SaveNote into a missing folder returned no error")
	}
}

func TestDelete(t *testing.T) {
	path := filepath.Join(t.TempDir(), "note.txt")
	if err := os.WriteFile(path, []byte("x"), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := DeleteNote(path); err != nil {
		t.Error(err)
	}
	if _, err := os.Stat(path); err == nil {
		t.Error("the note still exists after DeleteNote")
	}
	if err := DeleteNote(path); err != nil {
		t.Errorf("deleting a missing note: %v, want no error", err)
	}
}
