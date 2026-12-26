// uuids: uuid: names nobody else has
//
// With UUIDs every server can hand out IDs without asking a central database.
//
// YOUR TASK: write the three functions with github.com/google/uuid.
//
// Check it:  go run . check uuids
// Stuck?     go run . hint uuids

package uuids

// NewID returns a new version 7 UUID as a string.
func NewID() (string, error) {
	// TODO
	return "", nil
}

// Normalize checks an ID that came from a user and returns its standard
// spelling: lowercase, with dashes.
func Normalize(s string) (string, error) {
	// TODO
	return s, nil
}

// ForEmail always returns the same ID for the same address, ignoring case and
// spaces around it. Use the namespace uuid.NameSpaceURL.
func ForEmail(email string) string {
	// TODO
	return ""
}
