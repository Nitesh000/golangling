// panics: When all else fails
//
// panic stops the program. It is for bugs, not for expected problems. But a
// server must survive a bug in one request, so it catches panics at the border
// and turns them into errors. net/http does this, and now you will too.
//
// YOUR TASK: write Safely. It runs f and returns
//
//	nil                      when f finishes normally
//	"panic: <value>"         when f panics
//
// If the panic value is an error, errors.Is must still find it.
//
// Check it:  go run . check panics
// Stuck?     go run . hint panics

package panics

func Safely(f func()) error {
	// TODO
	f()
	return nil
}
