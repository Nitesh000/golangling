// tidy_folder: Tidy up the downloads folder (one possible solution)

package tidyfolder

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

// Tidy moves every file in dir into a subfolder named after its extension, in
// lower case: Cat.JPG goes to jpg/Cat.JPG. Files without an extension go to
// "other". It returns how many files it moved.
//
//   - Subfolders stay as they are, and so do hidden files like .env.
//   - Nothing is ever overwritten: when jpg/cat.jpg is taken, the file becomes
//     jpg/cat-1.jpg, then jpg/cat-2.jpg, and so on.
func Tidy(dir string) (int, error) {
	entries, err := os.ReadDir(dir)
	if err != nil {
		return 0, err
	}
	moved := 0
	for _, e := range entries {
		name := e.Name()
		if e.IsDir() || strings.HasPrefix(name, ".") {
			continue
		}
		folder := strings.ToLower(strings.TrimPrefix(filepath.Ext(name), "."))
		if folder == "" {
			folder = "other"
		}
		folder = filepath.Join(dir, folder)
		if err := os.MkdirAll(folder, 0o755); err != nil {
			return moved, err
		}
		if err := os.Rename(filepath.Join(dir, name), freeName(folder, name)); err != nil {
			return moved, err
		}
		moved++
	}
	return moved, nil
}

// freeName returns a path in folder that isn't taken yet.
func freeName(folder, name string) string {
	ext := filepath.Ext(name)
	base := strings.TrimSuffix(name, ext)
	target := filepath.Join(folder, name)
	for n := 1; ; n++ {
		if _, err := os.Lstat(target); err != nil {
			return target
		}
		target = filepath.Join(folder, fmt.Sprintf("%s-%d%s", base, n, ext))
	}
}
