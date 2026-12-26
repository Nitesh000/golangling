// versioning: Checkpoint: be the go command
//
// Module A needs yaml v1.2, module B needs yaml v1.4. Which one do you get? Go's
// answer is minimal version selection: the highest version anybody ASKS for,
// even if v1.9 exists. No solver, no lock file, no surprises.
//
// Version numbers are a promise: v1.4.2 to v1.4.3 fixes a bug, v1.5.0 adds
// something, and only v2.0.0 may break your code.
//
// YOUR TASK: write the heart of the go command.
//
// Check it:  go run . check versioning
// Stuck?     go run . hint versioning

package versioning

type Change int

const (
	Fix Change = iota
	Feature
	Breaking
)

// Compare returns a negative number if a is older than b, 0 if they are equal,
// and a positive number if a is newer. Versions look like v1.2.3 or
// v1.2.3-beta.
func Compare(a, b string) int {
	// TODO
	return 0
}

// NextVersion returns the version to publish after a change. Before v1.0.0
// nothing is promised yet, so a breaking change only raises the second number.
func NextVersion(current string, c Change) string {
	// TODO
	return current
}

// BuildList returns the version of every module in the build. graph contains
// the requirements ("yaml@v1.2.0") of each module version. The key "main" holds
// those of the program itself.
func BuildList(graph map[string][]string) map[string]string {
	// TODO
	return nil
}
