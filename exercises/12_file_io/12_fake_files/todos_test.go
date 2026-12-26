// fake_files: Test without touching the disk
//
// CountTodos in todos.go takes an fs.FS, so a test can hand it files that exist
// only in memory. That is faster than a real folder and leaves nothing behind:
//
//	fsys := fstest.MapFS{
//		"main.go": {Data: []byte("// TODO: dig\n")},
//	}
//
// YOUR TASK: test CountTodos well enough to catch all planted bugs.
//
// Check it:  go run . check fake_files
// Stuck?     go run . hint fake_files

package fakefiles

import (
	"testing"
	"testing/fstest"
)

func TestCountTodos(t *testing.T) {
	fsys := fstest.MapFS{
		"main.go": {Data: []byte("// TODO: dig\n")},
	}
	// TODO: more files, and compare the result with what you expect.
	CountTodos(fsys)
}
