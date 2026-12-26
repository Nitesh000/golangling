// time1: Dates, zones and deadlines (one possible solution)

package time1

import (
	"time"
	_ "time/tzdata" // brings the time zone database along, needed on Windows
)

// DaysUntil returns the number of days between two dates such as "2030-01-31".
func DaysUntil(from, to string) (int, error) {
	a, err := time.Parse(time.DateOnly, from)
	if err != nil {
		return 0, err
	}
	b, err := time.Parse(time.DateOnly, to)
	if err != nil {
		return 0, err
	}
	return int(b.Sub(a).Hours() / 24), nil
}

// InZone shows a moment as weekday and time in a zone like "Asia/Kolkata":
// "Tue 05:30".
func InZone(t time.Time, zone string) (string, error) {
	loc, err := time.LoadLocation(zone)
	if err != nil {
		return "", err
	}
	return t.In(loc).Format("Mon 15:04"), nil
}

// NextWorkday returns the same time on the next day that isn't a Saturday or
// Sunday.
func NextWorkday(t time.Time) time.Time {
	t = t.AddDate(0, 0, 1)
	for t.Weekday() == time.Saturday || t.Weekday() == time.Sunday {
		t = t.AddDate(0, 0, 1)
	}
	return t
}
