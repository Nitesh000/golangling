package openmodes

import (
	"io"
	"os"
	"path/filepath"
	"testing"
)

func puzzle1(path string) string {
	f, _ := os.OpenFile(path, os.O_WRONLY, 0o644)
	f.WriteString("HEY")
	f.Close()
	return content(path)
}

func puzzle2(path string) string {
	f, _ := os.Create(path)
	f.WriteString("HEY")
	f.Close()
	return content(path)
}

func puzzle3(path string) string {
	f, _ := os.OpenFile(path, os.O_WRONLY|os.O_APPEND, 0o644)
	f.WriteString("HEY")
	f.Close()
	return content(path)
}

func puzzle4(path string) string {
	f, _ := os.Create(path)
	defer f.Close()
	f.WriteString("HEY")
	data, _ := io.ReadAll(f) // the same f, right after writing
	return string(data)
}

func content(path string) string {
	data, _ := os.ReadFile(path)
	return string(data)
}

func TestPredictions(t *testing.T) {
	check := func(name, answer string, puzzle func(string) string) {
		t.Run(name, func(t *testing.T) {
			path := filepath.Join(t.TempDir(), "file.txt")
			if err := os.WriteFile(path, []byte("hello world"), 0o644); err != nil {
				t.Fatal(err)
			}
			if puzzle(path) != answer {
				t.Errorf("you predicted %q, and that's not it. Where does the write land?", answer)
			}
		})
	}
	check("puzzle1", Answer1, puzzle1)
	check("puzzle2", Answer2, puzzle2)
	check("puzzle3", Answer3, puzzle3)
	check("puzzle4", Answer4, puzzle4)
}
