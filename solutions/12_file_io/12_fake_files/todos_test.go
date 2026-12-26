// fake_files: Test without touching the disk (one possible solution)

package fakefiles

import (
	"maps"
	"testing"
	"testing/fstest"
)

func TestCountTodos(t *testing.T) {
	fsys := fstest.MapFS{
		"main.go":           {Data: []byte("// TODO: dig\ncode()\n// TODO: rest\n")},
		"done.go":           {Data: []byte("code()\n")},
		"README.md":         {Data: []byte("TODO: write this\n")},
		"internal/a/a.go":   {Data: []byte("// TODO\n")},
		"vendor/lib/lib.go": {Data: []byte("// TODO: not ours\n")},
	}
	got, err := CountTodos(fsys)
	if err != nil {
		t.Fatal(err)
	}
	want := map[string]int{"main.go": 2, "internal/a/a.go": 1}
	if !maps.Equal(got, want) {
		t.Errorf("CountTodos = %v, want %v", got, want)
	}
}
