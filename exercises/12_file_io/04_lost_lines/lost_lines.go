// lost_lines: Bug hunt: the vanishing diary
//
// A gopher keeps a diary, but pages keep disappearing. Entries are missing
// after saving, old ones vanish when new ones are added, and long ones never
// come back. And there is never an error message!
//
// YOUR TASK: find the bug in each of the three functions.
//
// Check it:  go run . check lost_lines
// Stuck?     go run . hint lost_lines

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
	return f.Close()
}

// Add puts one more entry at the end.
func Add(path, entry string) error {
	f, err := os.Create(path)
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
	for sc.Scan() {
		entries = append(entries, sc.Text())
	}
	return entries, nil
}
