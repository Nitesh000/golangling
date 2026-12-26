// wrapping: Leave a trail
//
// Low-level errors need context on their way up, but callers still want to
// recognise the cause. Wrapping does both:
//
//	return fmt.Errorf("load config: %w", err)
//	if errors.Is(err, fs.ErrNotExist) { ... }
//
// YOUR TASK: complete the three functions.
//
// Check it:  go run . check wrapping
// Stuck?     go run . hint wrapping

package wrapping

import "errors"

var (
	ErrNotFound  = errors.New("not found")
	ErrForbidden = errors.New("forbidden")
)

var users = map[int]string{1: "ada", 2: "root"}

// FindUser returns the user's name. Errors must wrap ErrNotFound or, for the
// user root, ErrForbidden, and mention the id: "user 7: not found".
func FindUser(id int) (string, error) {
	// TODO
	return users[id], nil
}

// Greeting calls FindUser and adds the context "greeting: " to any error.
func Greeting(id int) (string, error) {
	// TODO
	return "", nil
}

// StatusFor translates an error, however deeply wrapped, to an HTTP status:
// nil 200, ErrNotFound 404, ErrForbidden 403, anything else 500.
func StatusFor(err error) int {
	// TODO
	return 0
}
