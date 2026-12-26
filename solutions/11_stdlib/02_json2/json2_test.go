package json2

import (
	"encoding/json"
	"testing"
	"time"
)

func TestDuration(t *testing.T) {
	data, err := json.Marshal(Duration(90 * time.Second))
	if err != nil || string(data) != `"1m30s"` {
		t.Errorf("90s becomes %s (error %v), want %q", data, err, "1m30s")
	}
	var c Config
	if err := json.Unmarshal([]byte(`{"timeout":"250ms"}`), &c); err != nil || time.Duration(c.Timeout) != 250*time.Millisecond {
		t.Errorf("timeout = %v, error %v, want 250ms", time.Duration(c.Timeout), err)
	}
	if err := json.Unmarshal([]byte(`{"timeout":"soon"}`), &c); err == nil {
		t.Error(`"soon" was accepted as a duration`)
	}
}

func TestRetries(t *testing.T) {
	for in, want := range map[string]int{`{}`: 3, `{"retries":0}`: 0, `{"retries":7}`: 7} {
		var c Config
		if err := json.Unmarshal([]byte(in), &c); err != nil {
			t.Errorf("%s: %v", in, err)
		}
		if got := c.Effective(); got != want {
			t.Errorf("%s gives %d retries, want %d", in, got, want)
		}
	}
}
