// first_file: A note to yourself
//
// For small files two functions are all you need:
//
//	err := os.WriteFile("note.txt", []byte("hi"), 0o600)
//	data, err := os.ReadFile("note.txt")
//
// The number is the file's permissions: 0o600 lets only you read and write it,
// 0o644 lets others read it as well.
//
// YOUR TASK: write the three functions of a tiny note app.
//
// Check it:  go run . check first_file
// Stuck?     go run . hint first_file

package firstfile

// SaveNote replaces the note. Notes are private: only the owner may read them.
func SaveNote(path, text string) error {
	// TODO
	return nil
}

// LoadNote reads the note. No file simply means no note yet: that is "" and no
// error. Every other problem is an error.
func LoadNote(path string) (string, error) {
	// TODO
	return "", nil
}

// DeleteNote removes the note. Deleting a note that isn't there is fine.
func DeleteNote(path string) error {
	// TODO
	return nil
}
