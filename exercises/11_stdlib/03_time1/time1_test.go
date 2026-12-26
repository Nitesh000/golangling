package time1

import (
	"testing"
	"time"
)

func TestDaysUntil(t *testing.T) {
	if got, err := DaysUntil("2028-02-28", "2028-03-01"); got != 2 || err != nil {
		t.Errorf("2028-02-28 to 2028-03-01 = %d, %v, want 2 (it's a leap year)", got, err)
	}
	if got, _ := DaysUntil("2030-01-10", "2030-01-01"); got != -9 {
		t.Errorf("going back 9 days = %d, want -9", got)
	}
	if _, err := DaysUntil("tomorrow", "2030-01-01"); err == nil {
		t.Error(`"tomorrow" was accepted as a date`)
	}
}

func TestInZone(t *testing.T) {
	midnight := time.Date(2030, 1, 1, 0, 0, 0, 0, time.UTC) // a Tuesday
	for zone, want := range map[string]string{"Asia/Kolkata": "Tue 05:30", "America/New_York": "Mon 19:00"} {
		if got, err := InZone(midnight, zone); got != want || err != nil {
			t.Errorf("midnight UTC in %s = %q, %v, want %q", zone, got, err, want)
		}
	}
	if _, err := InZone(midnight, "Mars/Base"); err == nil {
		t.Error("an unknown zone must return an error")
	}
}

func TestNextWorkday(t *testing.T) {
	fri := time.Date(2030, 1, 4, 9, 0, 0, 0, time.UTC)
	if got, want := NextWorkday(fri), fri.AddDate(0, 0, 3); !got.Equal(want) {
		t.Errorf("after Friday comes %v, want %v", got, want)
	}
	if got, want := NextWorkday(fri.AddDate(0, 0, -1)), fri; !got.Equal(want) {
		t.Errorf("after Thursday comes %v, want %v", got, want)
	}
}
