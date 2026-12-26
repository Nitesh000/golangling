// cron1: cron: every weekday at nine
//
// Backups, reports, clean-up jobs: things that happen on a schedule. The
// package robfig/cron runs functions by cron expressions; knowing how to read
// those helps far beyond Go.
//
// YOUR TASK: fill in the expressions and write NextRuns.
//
// Check it:  go run . check cron1
// Stuck?     go run . hint cron1

package cron1

import "time"

const (
	EveryQuarterHour = "TODO" // at :00, :15, :30 and :45
	WeekdaysAtNine   = "TODO" // Monday to Friday, 9:00
	FirstOfMonth     = "TODO" // the 1st of every month, at midnight
)

// NextRuns returns the next n times after start at which spec is due.
func NextRuns(spec string, start time.Time, n int) ([]time.Time, error) {
	// TODO
	return nil, nil
}
