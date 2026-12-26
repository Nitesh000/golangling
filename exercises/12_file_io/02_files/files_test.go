package files

import (
	"errors"
	"io/fs"
	"os"
	"path/filepath"
	"slices"
	"testing"
)

func TestAppendAndCount(t *testing.T) {
	log := filepath.Join(t.TempDir(), "app.log")
	for _, l := range []string{"INFO start", "ERROR disk full", "INFO retry", "ERROR gave up"} {
		if err := AppendLine(log, l); err != nil {
			t.Fatal(err)
		}
	}
	if data, _ := os.ReadFile(log); string(data) != "INFO start\nERROR disk full\nINFO retry\nERROR gave up\n" {
		t.Errorf("the file contains %q", data)
	}
	if n, err := CountMatches(log, "ERROR"); n != 2 || err != nil {
		t.Errorf("CountMatches = %d, %v, want 2, nil", n, err)
	}
}

func TestMissing(t *testing.T) {
	if _, err := CountMatches("no/such/file", "x"); !errors.Is(err, fs.ErrNotExist) {
		t.Errorf("CountMatches on a missing file: err = %v, want fs.ErrNotExist", err)
	}
	if _, err := FindGo("no/such/dir"); !errors.Is(err, fs.ErrNotExist) {
		t.Errorf("FindGo on a missing folder: err = %v, want fs.ErrNotExist", err)
	}
}

func TestFindGo(t *testing.T) {
	root := t.TempDir()
	for _, name := range []string{"main.go", "README.md", "sub/util.go"} {
		p := filepath.Join(root, filepath.FromSlash(name))
		os.MkdirAll(filepath.Dir(p), 0o755)
		os.WriteFile(p, nil, 0o644)
	}
	got, err := FindGo(root)
	slices.Sort(got)
	if want := []string{"main.go", filepath.Join("sub", "util.go")}; err != nil || !slices.Equal(got, want) {
		t.Errorf("FindGo = %q, %v, want %q", got, err, want)
	}
}
