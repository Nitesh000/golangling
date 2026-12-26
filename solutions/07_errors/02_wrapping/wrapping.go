// wrapping: Leave a trail (one possible solution)

package wrapping

import (
	"errors"
	"fmt"
)

var (
	ErrNotFound  = errors.New("not found")
	ErrForbidden = errors.New("forbidden")
)

var users = map[int]string{1: "ada", 2: "root"}

// FindUser returns the user's name. Errors must wrap ErrNotFound or, for the
// user root, ErrForbidden, and mention the id: "user 7: not found".
func FindUser(id int) (string, error) {
	name, ok := users[id]
	if !ok {
		return "", fmt.Errorf("user %d: %w", id, ErrNotFound)
	}
	if name == "root" {
		return "", fmt.Errorf("user %d: %w", id, ErrForbidden)
	}
	return name, nil
}

// Greeting calls FindUser and adds the context "greeting: " to any error.
func Greeting(id int) (string, error) {
	name, err := FindUser(id)
	if err != nil {
		return "", fmt.Errorf("greeting: %w", err)
	}
	return "Hello, " + name + "!", nil
}

// StatusFor translates an error, however deeply wrapped, to an HTTP status:
// nil 200, ErrNotFound 404, ErrForbidden 403, anything else 500.
func StatusFor(err error) int {
	switch {
	case err == nil:
		return 200
	case errors.Is(err, ErrNotFound):
		return 404
	case errors.Is(err, ErrForbidden):
		return 403
	default:
		return 500
	}
}
