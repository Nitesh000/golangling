// uuids: uuid: names nobody else has (one possible solution)

package uuids

import (
	"strings"

	"github.com/google/uuid"
)

// NewID returns a new version 7 UUID as a string.
func NewID() (string, error) {
	id, err := uuid.NewV7()
	if err != nil {
		return "", err
	}
	return id.String(), nil
}

// Normalize checks an ID that came from a user and returns its standard
// spelling: lowercase, with dashes.
func Normalize(s string) (string, error) {
	id, err := uuid.Parse(s)
	if err != nil {
		return "", err
	}
	return id.String(), nil
}

// ForEmail always returns the same ID for the same address, ignoring case and
// spaces around it. Use the namespace uuid.NameSpaceURL.
func ForEmail(email string) string {
	email = strings.ToLower(strings.TrimSpace(email))
	return uuid.NewSHA1(uuid.NameSpaceURL, []byte(email)).String()
}
