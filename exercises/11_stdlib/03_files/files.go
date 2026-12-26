// files: Reading and writing files
//
// Real programs live on files. Reading line by line keeps memory use small even
// for giant logs.
//
// YOUR TASK: write the three functions. Hand every error back to the caller.
//
// Check it:  go run . check files
// Stuck?     go run . hint files

package files

// CountMatches returns how many lines of the file contain word.
func CountMatches(path, word string) (int, error) {
	// TODO
	return 0, nil
}

// AppendLine adds a line at the end of the file, creating it if necessary.
func AppendLine(path, line string) error {
	// TODO
	return nil
}

// FindGo returns all .go files below root, relative to root.
func FindGo(root string) ([]string, error) {
	// TODO
	return nil, nil
}
