// cron1: cron: every weekday at nine (one possible solution)

package cron1

import (
	"time"

	"github.com/robfig/cron/v3"
)

const (
	EveryQuarterHour = "*/15 * * * *"
	WeekdaysAtNine   = "0 9 * * 1-5"
	FirstOfMonth     = "0 0 1 * *"
)

// NextRuns returns the next n times after start at which spec is due.
func NextRuns(spec string, start time.Time, n int) ([]time.Time, error) {
	s, err := cron.ParseStandard(spec)
	if err != nil {
		return nil, err
	}
	out := make([]time.Time, 0, n)
	for t := start; len(out) < n; {
		t = s.Next(t)
		if t.IsZero() {
			break // a date that never comes, such as February 30th
		}
		out = append(out, t)
	}
	return out, nil
}
