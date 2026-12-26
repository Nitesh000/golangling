// reflect1: How do struct tags work?
//
// encoding/json, viper, validator and GORM all look at your structs while the
// program runs. They use reflect for that. You need it rarely, because it is slow
// and gives up the compiler's checks, but you should know how it works.
//
// YOUR TASK: write Load, which fills a struct from environment variables:
//
//	type Config struct {
//		Port    int           `env:"PORT" default:"8080"`
//		Timeout time.Duration `env:"TIMEOUT"`
//	}
//
// Check it:  go run . check reflect1
// Stuck?     go run . hint reflect1

package reflect1

import (
	"errors"
)

var ErrTarget = errors.New("target must be a pointer to a struct")

// Load sets all fields of target with an env tag. lookup is like os.LookupEnv.
// If a variable isn't set, the default tag counts, and without one the field
// keeps its value. The types string, int, bool and time.Duration are supported.
// Errors contain the name of the variable.
func Load(target any, lookup func(name string) (string, bool)) error {
	// TODO
	return nil
}
