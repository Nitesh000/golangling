package canary1

import (
	"fmt"
	"testing"

	"github.com/stretchr/testify/assert"
)

func count(feature string, percent int) (n int, users map[string]bool) {
	users = map[string]bool{}
	for i := range 10_000 {
		u := fmt.Sprint("user-", i)
		if Enabled(feature, u, percent) {
			users[u] = true
		}
	}
	return len(users), users
}

func TestShare(t *testing.T) {
	for _, p := range []int{0, 5, 50, 100} {
		n, _ := count("new-cart", p)
		assert.InDelta(t, p*100, n, 200, "%d percent of 10000 users", p)
	}
	n, _ := count("new-cart", 0)
	assert.Zero(t, n, "0 percent means nobody")
	n, _ = count("new-cart", 100)
	assert.Equal(t, 10_000, n, "100 percent means everybody")
}

func TestStable(t *testing.T) {
	_, few := count("new-cart", 5)
	_, again := count("new-cart", 5)
	_, many := count("new-cart", 50)
	assert.Equal(t, few, again, "users must not jump back and forth between versions")
	assert.NotEmpty(t, few)
	for u := range few {
		assert.True(t, many[u], "%s had the feature at 5 percent and lost it at 50", u)
	}
}

func TestOtherFeaturesOtherUsers(t *testing.T) {
	_, a := count("new-cart", 10)
	_, b := count("dark-mode", 10)
	both := 0
	for u := range a {
		if b[u] {
			both++
		}
	}
	assert.InDelta(t, 100, both, 60, "users who are in both groups of 10 percent")
}

func TestJudge(t *testing.T) {
	stable := Stats{Requests: 100_000, Errors: 1000} // 1 percent
	for _, tt := range []struct {
		stable, canary Stats
		want           Verdict
	}{
		{stable, Stats{99, 99}, Wait},
		{stable, Stats{1000, 10}, Continue},
		{stable, Stats{1000, 20}, Continue}, // exactly twice as many
		{stable, Stats{1000, 21}, Rollback},
		{Stats{100_000, 1}, Stats{1000, 10}, Continue}, // more than before, but just 1 percent
		{Stats{100_000, 0}, Stats{1000, 11}, Rollback},
		{Stats{0, 0}, Stats{1000, 0}, Continue},
	} {
		assert.Equal(t, tt.want, Judge(tt.stable, tt.canary), "stable %+v, canary %+v", tt.stable, tt.canary)
	}
}
