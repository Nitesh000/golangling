// fake_clock: Take control of time (one possible solution)

package fakeclock

import (
	"errors"
	"testing"
	"time"
)

func TestExpiry(t *testing.T) {
	now := time.Date(2030, 1, 1, 12, 0, 0, 0, time.UTC)
	s := NewSession(func() time.Time { return now })

	now = now.Add(29 * time.Minute)
	if s.Expired() {
		t.Error("expired after 29 minutes, want it to last 30")
	}
	now = now.Add(time.Minute)
	if !s.Expired() {
		t.Error("not expired after 30 minutes")
	}
	if err := s.Touch(); !errors.Is(err, ErrExpired) {
		t.Errorf("Touch on an expired session = %v, want %v", err, ErrExpired)
	}
	if !s.Expired() {
		t.Error("Touch revived an expired session")
	}
}

func TestTouchExtends(t *testing.T) {
	now := time.Date(2030, 1, 1, 12, 0, 0, 0, time.UTC)
	s := NewSession(func() time.Time { return now })
	for range 3 {
		now = now.Add(20 * time.Minute)
		if err := s.Touch(); err != nil {
			t.Fatalf("Touch after 20 minutes = %v, want nil", err)
		}
	}
}
