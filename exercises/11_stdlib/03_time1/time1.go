// time1: Dates, zones and deadlines
//
// Go describes date formats by example. The example is always the same moment:
//
//	Mon Jan 2 15:04:05 2006
//
// Write that moment in the format you want, and you have your layout.
//
// YOUR TASK: write the three functions.
//
// Check it:  go run . check time1
// Stuck?     go run . hint time1

package time1

import (
	"time"
	_ "time/tzdata" // brings the time zone database along, needed on Windows
)

// DaysUntil returns the number of days between two dates such as "2030-01-31".
func DaysUntil(from, to string) (int, error) {
	// TODO
	return 0, nil
}

// InZone shows a moment as weekday and time in a zone like "Asia/Kolkata":
// "Tue 05:30".
func InZone(t time.Time, zone string) (string, error) {
	// TODO
	return "", nil
}

// NextWorkday returns the same time on the next day that isn't a Saturday or
// Sunday.
func NextWorkday(t time.Time) time.Time {
	// TODO
	return t
}
