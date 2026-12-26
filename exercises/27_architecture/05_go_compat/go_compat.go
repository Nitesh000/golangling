// go_compat: Don't break your users
//
// You maintain a library with 3000 users. Version 1.4 had
//
//	func Fetch(url string) (string, error)
//	type Logger interface{ Log(msg string) }
//
// A colleague has added retries for 1.5. Now nobody's code compiles any more, and
// the issues pile up. A v2 would be allowed to do that, a v1.5 is not.
//
// YOUR TASK: keep the retries, but let old code compile and work as before. The
// tests contain both old and new code.
//
// Check it:  go run . check go_compat
// Stuck?     go run . hint go_compat

package gocompat

// Get does the work. The tests replace it.
var Get = func(url string) (string, error) { return "", nil }

// Logger receives messages.
type Logger interface {
	Log(msg string)
	LogRetry(url string)
}

// Fetch loads a page, and tries again up to retries times.
func Fetch(url string, retries int, l Logger) (string, error) {
	body, err := Get(url)
	for ; err != nil && retries > 0; retries-- {
		if l != nil {
			l.LogRetry(url)
		}
		body, err = Get(url)
	}
	if err != nil && l != nil {
		l.Log("failed: " + url)
	}
	return body, err
}
