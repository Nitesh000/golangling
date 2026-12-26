package cron1

import (
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestNextRuns(t *testing.T) {
	friday := time.Date(2030, 1, 4, 10, 7, 0, 0, time.UTC)
	for _, tt := range []struct {
		name, spec string
		want       []string
	}{
		{"every quarter of an hour", EveryQuarterHour, []string{"Fri 01-04 10:15", "Fri 01-04 10:30", "Fri 01-04 10:45"}},
		{"weekdays at nine", WeekdaysAtNine, []string{"Mon 01-07 09:00", "Tue 01-08 09:00", "Wed 01-09 09:00"}},
		{"first of the month", FirstOfMonth, []string{"Fri 02-01 00:00", "Fri 03-01 00:00", "Mon 04-01 00:00"}},
	} {
		t.Run(tt.name, func(t *testing.T) {
			runs, err := NextRuns(tt.spec, friday, 3)
			require.NoError(t, err)
			var got []string
			for _, r := range runs {
				got = append(got, r.Format("Mon 01-02 15:04"))
			}
			assert.Equal(t, tt.want, got)
		})
	}
	_, err := NextRuns("whenever", friday, 1)
	assert.Error(t, err)
}
