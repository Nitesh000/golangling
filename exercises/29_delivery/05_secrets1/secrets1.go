// secrets1: Passwords that don't talk
//
// Most passwords don't get stolen by hackers in hoods. They are in log files, error
// messages and Git repositories. Make a type that refuses to be printed.
//
// Where do secrets come from? Never from the code. The platform passes them in as
// environment variables, or better as files (DB_PASSWORD_FILE=/run/secrets/db),
// because others can't see those in the list of processes.
//
// YOUR TASK: write the methods of Secret, and Load.
//
// Check it:  go run . check secrets1
// Stuck?     go run . hint secrets1

package secrets1

type Secret struct{ value string }

func New(s string) Secret { return Secret{s} }

// Reveal returns the real value. The name makes it easy to find all places where
// that happens.
func (s Secret) Reveal() string { return s.value }

// TODO: print "[secret]" with fmt, encoding/json and log/slog.

// Load returns the secret called name. If name_FILE is set, it contains the path
// of a file with the secret, and a line break at the end of that file doesn't
// count. Otherwise name itself contains it. A missing or empty secret is an
// error.
func Load(name string, getenv func(string) string) (Secret, error) {
	// TODO
	return Secret{}, nil
}
