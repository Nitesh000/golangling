package lostlines

import (
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

func TestSave(t *testing.T) {
	path := filepath.Join(t.TempDir(), "diary.txt")
	if err := Save(path, []string{"dug a hole", "found a carrot"}); err != nil {
		t.Fatal(err)
	}
	if data, _ := os.ReadFile(path); string(data) != "dug a hole\nfound a carrot\n" {
		t.Errorf("Save returned no error, but the file contains %q", data)
	}
}

func TestAdd(t *testing.T) {
	path := filepath.Join(t.TempDir(), "diary.txt")
	for _, e := range []string{"monday", "tuesday", "wednesday"} {
		if err := Add(path, e); err != nil {
			t.Fatal(err)
		}
	}
	if data, _ := os.ReadFile(path); string(data) != "monday\ntuesday\nwednesday\n" {
		t.Errorf("after adding three days the file contains %q", data)
	}
}

func TestReadLongEntry(t *testing.T) {
	path := filepath.Join(t.TempDir(), "diary.txt")
	long := strings.Repeat("dig ", 50_000)
	if err := os.WriteFile(path, []byte("short\n"+long+"\nlast\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	got, err := Read(path)
	if err != nil {
		t.Fatalf("Read: %v. Entries of 200 KB are allowed", err)
	}
	if !slices.Equal(got, []string{"short", long, "last"}) {
		t.Errorf("Read returned %d of 3 entries, and no error", len(got))
	}
}

func TestReadReportsProblems(t *testing.T) {
	path := filepath.Join(t.TempDir(), "diary.txt")
	if err := os.WriteFile(path, []byte("short\n"+strings.Repeat("x", 11<<20)+"\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if _, err := Read(path); err == nil {
		t.Error("an entry of 11 MB is too long, but Read returned no error")
	}
}
