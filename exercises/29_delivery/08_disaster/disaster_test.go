package disaster

import (
	"crypto/sha256"
	"encoding/hex"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
)

func backup(seq int, data string) Backup {
	sum := sha256.Sum256([]byte(data))
	return Backup{seq, []byte(data), hex.EncodeToString(sum[:])}
}

var (
	backups = []Backup{backup(2, `{"ada":"1","bob":"2"}`), backup(5, `{"ada":"10","cleo":"3"}`), backup(0, `{}`)}
	log     = []Change{{4, "bob", ""}, {1, "ada", "1"}, {2, "bob", "2"}, {3, "ada", "10"}, {5, "cleo", "3"}, {6, "dan", "4"}, {7, "ada", ""}}
)

func TestRestore(t *testing.T) {
	for until, want := range map[int]map[string]string{
		7: {"cleo": "3", "dan": "4"},
		6: {"ada": "10", "cleo": "3", "dan": "4"}, // the moment before Ada was deleted
		5: {"ada": "10", "cleo": "3"},
		4: {"ada": "10"},
		0: {},
	} {
		got, err := Restore(backups, log, until)
		assert.NoError(t, err)
		assert.Equal(t, want, got, "after change %d", until)
	}
}

func TestBrokenBackup(t *testing.T) {
	broken := []Backup{backups[0], backups[1]}
	broken[1].Data = []byte(`{"ada":"99","cleo":"3"}`) // one bit has flipped
	got, err := Restore(broken, log, 6)
	assert.NoError(t, err)
	assert.Equal(t, map[string]string{"ada": "10", "cleo": "3", "dan": "4"}, got, "use the older backup and more of the log")
	_, err = Restore(broken[1:], log, 6)
	assert.ErrorIs(t, err, ErrNoBackup)
	_, err = Restore(backups[1:2], log, 3)
	assert.ErrorIs(t, err, ErrNoBackup, "a backup from later is no help")
}

func TestGap(t *testing.T) {
	_, err := Restore(backups[:1], []Change{{3, "a", "1"}, {5, "b", "2"}}, 5)
	assert.ErrorIs(t, err, ErrGap)
	_, err = Restore(backups[:1], []Change{{3, "a", "1"}}, 4)
	assert.ErrorIs(t, err, ErrGap, "the end is missing, and nobody should believe that all is well")
}

func TestKeep(t *testing.T) {
	now := time.Date(2026, 3, 31, 12, 0, 0, 0, time.UTC) // a Tuesday
	var all []time.Time
	for d := range 60 { // one backup each night at 3 am, in the wrong order
		all = append([]time.Time{time.Date(2026, 3, 31-d, 3, 0, 0, 0, time.UTC)}, all...)
	}
	var got []string
	for _, b := range Keep(all, now) {
		got = append(got, b.Format("01-02"))
	}
	assert.Equal(t, []string{"03-31", "03-30", "03-29", "03-28", "03-27", "03-26", "03-25", // the last 7 days
		"03-22", "03-15", "03-08"}, got) // then the Sundays
}
