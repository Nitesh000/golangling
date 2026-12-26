// files: Reading and writing files (one possible solution)

package files

import (
	"bufio"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
)

// CountMatches returns how many lines of the file contain word.
func CountMatches(path, word string) (int, error) {
	f, err := os.Open(path)
	if err != nil {
		return 0, err
	}
	defer f.Close()
	n := 0
	sc := bufio.NewScanner(f)
	for sc.Scan() {
		if strings.Contains(sc.Text(), word) {
			n++
		}
	}
	return n, sc.Err()
}

// AppendLine adds a line at the end of the file, creating it if necessary.
func AppendLine(path, line string) error {
	f, err := os.OpenFile(path, os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0o644)
	if err != nil {
		return err
	}
	if _, err := f.WriteString(line + "\n"); err != nil {
		f.Close()
		return err
	}
	return f.Close() // a failed Close can mean lost data
}

// FindGo returns all .go files below root, relative to root.
func FindGo(root string) ([]string, error) {
	var out []string
	err := filepath.WalkDir(root, func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if d.IsDir() || filepath.Ext(path) != ".go" {
			return nil
		}
		rel, err := filepath.Rel(root, path)
		out = append(out, rel)
		return err
	})
	return out, err
}
