// json2: JSON with your own rules
//
// A time.Duration becomes a huge number of nanoseconds in JSON. In a config
// file people would rather write "1m30s".
//
// YOUR TASK:
//  1. Give Duration the methods MarshalJSON and UnmarshalJSON.
//  2. Change Config so Effective can tell "retries": 0 from a missing retries.
//
// Check it:  go run . check json2
// Stuck?     go run . hint json2

package json2

import "time"

type Duration time.Duration

// TODO: the two methods. time.ParseDuration and Duration.String will help.

type Config struct {
	Timeout Duration `json:"timeout"`
	Retries int      `json:"retries"`
}

// Effective returns the number of retries: the configured one, even if it is
// 0, or 3 when the config doesn't mention retries.
func (c Config) Effective() int {
	// TODO
	return c.Retries
}
