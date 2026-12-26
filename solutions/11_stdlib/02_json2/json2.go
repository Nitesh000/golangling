// json2: JSON with your own rules (one possible solution)

package json2

import (
	"encoding/json"
	"time"
)

type Duration time.Duration

func (d Duration) MarshalJSON() ([]byte, error) {
	return json.Marshal(time.Duration(d).String())
}

func (d *Duration) UnmarshalJSON(data []byte) error {
	var s string
	if err := json.Unmarshal(data, &s); err != nil {
		return err
	}
	parsed, err := time.ParseDuration(s)
	if err != nil {
		return err
	}
	*d = Duration(parsed)
	return nil
}

type Config struct {
	Timeout Duration `json:"timeout"`
	Retries *int     `json:"retries"`
}

// Effective returns the number of retries: the configured one, even if it is
// 0, or 3 when the config doesn't mention retries.
func (c Config) Effective() int {
	if c.Retries == nil {
		return 3
	}
	return *c.Retries
}
