// safe_save: Never half a file
//
// os.WriteFile first empties the file and then fills it. If the power fails in
// between, the old version is gone and the new one is incomplete.
//
// Editors and databases use a trick: write a temporary file next to the real
// one, then rename it. Renaming happens in one step, so everybody sees either
// the complete old file or the complete new one.
//
// YOUR TASK: write Save with that trick.
//
// Check it:  go run . check safe_save
// Stuck?     go run . hint safe_save

package safesave

import "io"

// Save lets write produce the new content of the file at path. If anything goes
// wrong, the old file stays as it was and no other files are left behind.
func Save(path string, write func(w io.Writer) error) error {
	// TODO
	return nil
}
