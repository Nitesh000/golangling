// lost_lines: Bug hunt: the vanishing diary (one possible solution)

package lostlines

import (
	"bufio"
	"fmt"
	"os"
)

// Save writes a new diary with one entry per line.
func Save(path string, entries []string) error {
	f, err := os.Create(path)
	if err != nil {
		return err
	}
	w := bufio.NewWriter(f)
	for _, e := range entries {
		fmt.Fprintln(w, e)
	}
	if err := w.Flush(); err != nil { // also reports errors of earlier writes
		f.Close()
		return err
	}
	return f.Close()
}

// Add puts one more entry at the end.
func Add(path, entry string) error {
	f, err := os.OpenFile(path, os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0o644)
	if err != nil {
		return err
	}
	if _, err := fmt.Fprintln(f, entry); err != nil {
		f.Close()
		return err
	}
	return f.Close()
}

// Read returns all entries. Entries can be up to 10 MB long. If the diary
// can't be read to the end, Read must say so.
func Read(path string) ([]string, error) {
	f, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer f.Close()
	var entries []string
	sc := bufio.NewScanner(f)
	sc.Buffer(nil, 10<<20+1) // plus the line break
	for sc.Scan() {
		entries = append(entries, sc.Text())
	}
	return entries, sc.Err()
}
