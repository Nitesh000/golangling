package embedfiles

import (
	"errors"
	"io/fs"
	"slices"
	"testing"
	"testing/fstest"
)

func TestEmbedded(t *testing.T) {
	if _, err := fs.Stat(Templates, "templates/welcome.txt"); err != nil {
		t.Fatalf("templates/welcome.txt is not inside the program: %v", err)
	}
	names, err := Names(Templates)
	if want := []string{"bye", "welcome"}; !slices.Equal(names, want) || err != nil {
		t.Errorf("Names = %q, %v, want %q", names, err, want)
	}
	got, err := Render(Templates, "welcome", "Ada")
	if want := "Welcome, Ada!\nAda, your tunnel is ready.\n"; got != want || err != nil {
		t.Errorf("Render = %q, %v\nwant %q", got, err, want)
	}
}

// fstest.MapFS is a file system that exists only in memory.
func TestOtherFileSystems(t *testing.T) {
	fsys := fstest.MapFS{
		"templates/hi.txt":    {Data: []byte("Hi {name}")},
		"templates/notes.md":  {Data: []byte("not a template")},
		"elsewhere/other.txt": {Data: []byte("not in the folder")},
	}
	if names, err := Names(fsys); !slices.Equal(names, []string{"hi"}) || err != nil {
		t.Errorf("Names = %q, %v, want only hi", names, err)
	}
	if got, err := Render(fsys, "hi", "Bob"); got != "Hi Bob" || err != nil {
		t.Errorf("Render = %q, %v, want \"Hi Bob\"", got, err)
	}
	if _, err := Render(fsys, "nope", "Bob"); !errors.Is(err, fs.ErrNotExist) {
		t.Errorf("a missing template: err = %v, want fs.ErrNotExist", err)
	}
}
