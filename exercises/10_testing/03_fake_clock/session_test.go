// fake_clock: Take control of time
//
// How do you test something that takes 30 minutes? Not by waiting! The code
// under test gets its clock from outside, so your test can bring its own.
//
// YOUR TASK: test Session. Read session.go first, then think of what could go
// wrong. The planted bugs will.
//
// Check it:  go run . check fake_clock
// Stuck?     go run . hint fake_clock

package fakeclock

import (
	"testing"
	"time"
)

func TestSession(t *testing.T) {
	now := time.Date(2030, 1, 1, 12, 0, 0, 0, time.UTC)
	s := NewSession(func() time.Time { return now })

	if s.Expired() {
		t.Error("a new session has expired already")
	}
	// TODO: move the clock with now = now.Add(...) and check again.
}
