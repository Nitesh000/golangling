// disaster: Checkpoint: the day the database burned
//
// Everybody has backups. Then the day comes, and the newest one is broken, nobody
// has ever tried to restore one, and somebody deleted a table three hours ago,
// which has been in all copies since. (Replicas aren't backups. They copy
// mistakes, too.)
//
// Two numbers describe a plan: how much data you may lose (RPO), and how long you
// may be offline (RTO). A backup every night plus a log of all changes since then
// lets you go back to any moment.
//
// YOUR TASK: write Restore and Keep.
//
// Check it:  go run . check disaster
// Stuck?     go run . hint disaster

package disaster

import (
	"errors"
	"time"
)

var (
	ErrNoBackup = errors.New("no usable backup")
	ErrGap      = errors.New("a part of the log is missing")
)

// Backup contains all data after the change number Seq, as a JSON object.
type Backup struct {
	Seq    int
	Data   []byte
	SHA256 string // of Data, in hex
}

// Change is one entry of the log. An empty Value means that Key was deleted.
type Change struct {
	Seq        int
	Key, Value string
}

// Restore returns the data as it was after the change number until. It uses the
// newest backup that is intact and not newer than until, and then the log.
// Neither backups nor the log have to be in order. It returns ErrNoBackup if there
// is no usable backup, and ErrGap if a change between the backup and until is
// missing.
func Restore(backups []Backup, log []Change, until int) (map[string]string, error) {
	// TODO
	return nil, nil
}

// Keep returns which backups to keep, the newest first: all that are less than 7
// days old, and for those less than 28 days old the newest one of each calendar
// week (ISO, from Monday to Sunday) that has none so far.
func Keep(backups []time.Time, now time.Time) []time.Time {
	// TODO
	return backups
}
