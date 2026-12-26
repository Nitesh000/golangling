package course

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func load(t *testing.T) *Course {
	t.Helper()
	c, err := Load("../..")
	if err != nil {
		t.Fatal(err)
	}
	return c
}

func TestFind(t *testing.T) {
	c := load(t)
	want := c.All[0]
	for _, name := range []string{want.ID, "1", want.RelDir(), want.MainFile()} {
		got, err := c.Find(name)
		if err != nil || got != want {
			t.Errorf("Find(%q) = %v, %v; want %s", name, got, err, want.ID)
		}
	}
	if _, err := c.Find("no_such_exercise"); err == nil {
		t.Error("Find accepted an unknown exercise")
	}
}

func TestEveryExerciseIsComplete(t *testing.T) {
	seen := map[string]bool{}
	for _, e := range load(t).All {
		if seen[e.ID] {
			t.Errorf("%s: id used twice", e.ID)
		}
		seen[e.ID] = true
		if len(e.Hints) < 2 || len(e.Concepts) == 0 || e.Level < 1 || e.Level > 5 {
			t.Errorf("%s: needs two hints, a concept and a level from 1 to 5", e.ID)
		}
	}
}

// Reset must restore the original and keep the learner's version.
func TestReset(t *testing.T) {
	root := t.TempDir()
	for _, dir := range []string{"curriculum", "exercises"} {
		if err := os.CopyFS(filepath.Join(root, dir), os.DirFS("../../"+dir)); err != nil {
			t.Fatal(err)
		}
	}
	c, err := Load(root)
	if err != nil {
		t.Fatal(err)
	}
	e := c.All[0]
	path := c.Path(e.MainFile())
	original, _ := os.ReadFile(path)
	const mine = "package main // my attempt\n"
	if err := os.WriteFile(path, []byte(mine), 0o644); err != nil {
		t.Fatal(err)
	}
	if !c.Touched(e) {
		t.Error("Touched = false after an edit")
	}
	if _, err := c.Reset(e); err != nil {
		t.Fatal(err)
	}
	if got, _ := os.ReadFile(path); string(got) != string(original) {
		t.Error("Reset did not restore the original")
	}
	found := false
	_ = filepath.WalkDir(filepath.Join(root, ".golangling", "backup"), func(p string, d os.DirEntry, err error) error {
		if err == nil && !d.IsDir() {
			data, _ := os.ReadFile(p)
			found = found || strings.Contains(string(data), "my attempt")
		}
		return nil
	})
	if !found {
		t.Error("Reset kept no backup")
	}
}
