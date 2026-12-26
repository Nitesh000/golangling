package foldersync

import (
	"errors"
	"io/fs"
	"maps"
	"os"
	"path/filepath"
	"testing"
	"time"
)

var monday = time.Date(2026, 3, 2, 9, 0, 0, 0, time.UTC)

func write(t *testing.T, dir, name, text string, when time.Time) {
	t.Helper()
	p := filepath.Join(dir, filepath.FromSlash(name))
	if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(p, []byte(text), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.Chtimes(p, when, when); err != nil {
		t.Fatal(err)
	}
}

func files(t *testing.T, dir string) map[string]string {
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

func sync(t *testing.T, src, dst string, want Stats) {
	t.Helper()
	got, err := Sync(src, dst)
	if err != nil {
		t.Fatal(err)
	}
	if got != want {
		t.Errorf("Sync = %+v, want %+v", got, want)
	}
	if a, b := files(t, src), files(t, dst); !maps.Equal(a, b) {
		t.Errorf("the backup contains\n     %v\nwant %v", b, a)
	}
}

func TestSync(t *testing.T) {
	src, dst := t.TempDir(), filepath.Join(t.TempDir(), "new", "backup")
	write(t, src, "a.txt", "aaa", monday)
	write(t, src, "sub/deep/b.txt", "bbb", monday)
	sync(t, src, dst, Stats{Copied: 2})
	sync(t, src, dst, Stats{Skipped: 2})

	write(t, src, "a.txt", "AAA", monday.Add(time.Hour)) // same size, later
	write(t, src, "c.txt", "ccc", monday)
	if err := os.Remove(filepath.Join(src, "sub", "deep", "b.txt")); err != nil {
		t.Fatal(err)
	}
	sync(t, src, dst, Stats{Copied: 2, Deleted: 1})
}

func TestMissingSourceDeletesNothing(t *testing.T) {
	dst := t.TempDir()
	write(t, dst, "precious.txt", "photos of the kids", monday)
	if _, err := Sync(filepath.Join(t.TempDir(), "unplugged"), dst); err == nil {
		t.Error("a missing source returned no error")
	}
	if len(files(t, dst)) != 1 {
		t.Error("the source was missing, and Sync deleted the whole backup!")
	}
}

func TestNested(t *testing.T) {
	src := t.TempDir()
	write(t, src, "a.txt", "aaa", monday)
	for _, dst := range []string{src, filepath.Join(src, "backup")} {
		if _, err := Sync(src, dst); !errors.Is(err, ErrNested) {
			t.Errorf("Sync into %s: err = %v, want ErrNested", dst, err)
		}
	}
	if got := files(t, src); len(got) != 1 {
		t.Errorf("the source changed: %v", got)
	}
	// A similar name is not a subfolder.
	if _, err := Sync(src, src+"-backup"); err != nil {
		t.Errorf("Sync into a folder next to the source: %v", err)
	}
}
