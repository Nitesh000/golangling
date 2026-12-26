// secrets1: Passwords that don't talk (one possible solution)

package secrets1

import (
	"fmt"
	"log/slog"
	"os"
	"strings"
)

type Secret struct{ value string }

const redacted = "[secret]"

func (Secret) String() string               { return redacted }
func (Secret) GoString() string             { return redacted }
func (Secret) MarshalJSON() ([]byte, error) { return []byte(`"` + redacted + `"`), nil }
func (Secret) LogValue() slog.Value         { return slog.StringValue(redacted) }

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
	value := getenv(name)
	if path := getenv(name + "_FILE"); path != "" {
		data, err := os.ReadFile(path)
		if err != nil {
			return Secret{}, fmt.Errorf("%s_FILE: %w", name, err)
		}
		value = strings.TrimRight(string(data), "\r\n")
	}
	if value == "" {
		return Secret{}, fmt.Errorf("%s is not set", name)
	}
	return Secret{value}, nil
}
