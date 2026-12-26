// testify: testify: assertions that read well (one possible solution)

package testify

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestDiscount(t *testing.T) {
	for _, tt := range []struct{ cents, percent, want int }{
		{1000, 10, 900},
		{1000, 0, 1000},
		{1000, 100, 0},
		{999, 5, 950}, // 49.95 cents off is rounded down to 49
	} {
		got, err := Discount(tt.cents, tt.percent)
		require.NoError(t, err)
		assert.Equal(t, tt.want, got, "%d%% off %d", tt.percent, tt.cents)
	}
	for _, percent := range []int{-1, 101} {
		_, err := Discount(1000, percent)
		assert.ErrorIs(t, err, ErrPercent, "percent %d", percent)
	}
}
