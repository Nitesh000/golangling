// disaster: Checkpoint: the day the database burned (one possible solution)

package disaster

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"maps"
	"slices"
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
	data, seq, err := newest(backups, until)
	if err != nil {
		return nil, err
	}
	log = slices.SortedFunc(slices.Values(log), func(a, b Change) int { return a.Seq - b.Seq })
	for _, c := range log {
		if c.Seq <= seq || c.Seq > until {
			continue
		}
		if c.Seq != seq+1 {
			return nil, ErrGap
		}
		seq = c.Seq
		if c.Value == "" {
			delete(data, c.Key)
		} else {
			data[c.Key] = c.Value
		}
	}
	if seq != until {
		return nil, ErrGap
	}
	return data, nil
}

func newest(backups []Backup, until int) (map[string]string, int, error) {
	backups = slices.SortedFunc(slices.Values(backups), func(a, b Backup) int { return b.Seq - a.Seq })
	for _, b := range backups {
		sum := sha256.Sum256(b.Data)
		if b.Seq > until || hex.EncodeToString(sum[:]) != b.SHA256 {
			continue
		}
		data := map[string]string{}
		if json.Unmarshal(b.Data, &data) == nil {
			return maps.Clone(data), b.Seq, nil
		}
	}
	return nil, 0, ErrNoBackup
}

// Keep returns which backups to keep, the newest first: all that are less than 7
// days old, and for those less than 28 days old the newest one of each calendar
// week (ISO, from Monday to Sunday) that has none so far.
func Keep(backups []time.Time, now time.Time) []time.Time {
	const day = 24 * time.Hour
	type week struct{ year, week int }
	have := map[week]bool{}
	var keep []time.Time
	for _, t := range slices.SortedFunc(slices.Values(backups), func(a, b time.Time) int { return b.Compare(a) }) {
		var w week
		w.year, w.week = t.ISOWeek()
		age := now.Sub(t)
		if age < 7*day || age < 28*day && !have[w] {
			keep = append(keep, t)
			have[w] = true
		}
	}
	return keep
}
