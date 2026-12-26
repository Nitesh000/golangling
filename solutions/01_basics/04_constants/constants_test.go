package constants

import "testing"

func TestSecondsPerHour(t *testing.T) {
	if SecondsPerHour != 3600 {
		t.Errorf("SecondsPerHour = %d, want 3600", SecondsPerHour)
	}
}

func TestWeekdays(t *testing.T) {
	days := []Weekday{Monday, Tuesday, Wednesday, Thursday, Friday, Saturday, Sunday}
	for i, d := range days {
		if int(d) != i+1 {
			t.Errorf("day number %d of the week has the value %d, want %d", i+1, d, i+1)
		}
	}
}
