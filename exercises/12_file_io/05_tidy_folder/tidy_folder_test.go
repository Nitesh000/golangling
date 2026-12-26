package tidyfolder

import (
	"io/fs"
	"maps"
	"os"
	"path/filepath"
	"testing"
)

// fill creates files in a new folder. Each file contains its text.
func fill(t *testing.T, files map[string]string) string {
	t.Helper()
	dir := t.TempDir()
	for name, text := range files {
		p := filepath.Join(dir, filepath.FromSlash(name))
		if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(p, []byte(text), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	return dir
}

// list returns all files below dir with their text.
func list(t *testing.T, dir string) map[string]string {
	t.Helper()
	out := map[string]string{}
	fsys := os.DirFS(dir)
	err := fs.WalkDir(fsys, ".", func(p string, d fs.DirEntry, err error) error {
		if err != nil || d.IsDir() {
			return err
		}
		data, err := fs.ReadFile(fsys, p)
		out[p] = string(data)
		return err
	})
	if err != nil {
		t.Fatal(err)
	}
	return out
}

func check(t *testing.T, before, after map[string]string, moved int) {
	t.Helper()
	dir := fill(t, before)
	n, err := Tidy(dir)
	if err != nil {
		t.Fatal(err)
	}
	if n != moved {
		t.Errorf("Tidy says it moved %d files, want %d", n, moved)
	}
	if got := list(t, dir); !maps.Equal(got, after) {
		t.Errorf("the folder now contains\n     %v\nwant %v", got, after)
	}
}

func TestSortsByExtension(t *testing.T) {
	check(t,
		map[string]string{"Cat.JPG": "meow", "invoice.pdf": "42", "backup.tar.gz": "zzz", "README": "hi"},
		map[string]string{"jpg/Cat.JPG": "meow", "pdf/invoice.pdf": "42", "gz/backup.tar.gz": "zzz", "other/README": "hi"}, 4)
}

func TestLeavesFoldersAndHiddenFilesAlone(t *testing.T) {
	files := map[string]string{"holiday/beach.jpg": "sun", ".env": "KEY=1"}
	check(t, files, files, 0)
}

func TestNeverOverwrites(t *testing.T) {
	check(t,
		map[string]string{"cat.jpg": "new", "jpg/cat.jpg": "old", "jpg/cat-1.jpg": "older"},
		map[string]string{"jpg/cat.jpg": "old", "jpg/cat-1.jpg": "older", "jpg/cat-2.jpg": "new"}, 1)
}

func TestTwiceIsHarmless(t *testing.T) {
	dir := fill(t, map[string]string{"a.txt": "a"})
	Tidy(dir)
	if n, err := Tidy(dir); n != 0 || err != nil {
		t.Errorf("the second Tidy = %d, %v, want 0, nil", n, err)
	}
}

func TestMissingFolder(t *testing.T) {
	if _, err := Tidy(filepath.Join(t.TempDir(), "nope")); err == nil {
		t.Error("Tidy on a missing folder returned no error")
	}
}
