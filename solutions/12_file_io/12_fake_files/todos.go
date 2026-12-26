package fakefiles

import (
	"io/fs"
	"path"
	"strings"
)

// CountTodos counts the lines containing "TODO" in all .go files of fsys,
// including those in subfolders. Folders called vendor are skipped, because
// that is other people's code. Files without a TODO are not in the result.
func CountTodos(fsys fs.FS) (map[string]int, error) {
	out := map[string]int{}
	err := fs.WalkDir(fsys, ".", func(p string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if d.IsDir() && d.Name() == "vendor" {
			return fs.SkipDir
		}
		if d.IsDir() || path.Ext(p) != ".go" {
			return nil
		}
		data, err := fs.ReadFile(fsys, p)
		if err != nil {
			return err
		}
		n := 0
		for line := range strings.Lines(string(data)) {
			if strings.Contains(line, "TODO") {
				n++
			}
		}
		if n > 0 {
			out[p] = n
		}
		return nil
	})
	return out, err
}
