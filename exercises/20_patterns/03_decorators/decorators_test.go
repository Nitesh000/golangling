package decorators

import (
	"errors"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
)

var (
	errA = errors.New("a is down")
	errB = errors.New("b is down")
)

func fixed(rate float64, err error) Rates {
	return RatesFunc(func(string) (float64, error) { return rate, err })
}

func TestStats(t *testing.T) {
	var st Stats
	WithStats(fixed(1, nil), &st).Rate("EUR")
	WithStats(fixed(0, errA), &st).Rate("EUR")
	assert.Equal(t, Stats{Calls: 2, Failures: 1}, st)
}

func TestCache(t *testing.T) {
	now := time.Date(2030, 1, 1, 0, 0, 0, 0, time.UTC)
	var st Stats
	var err error
	source := RatesFunc(func(c string) (float64, error) { return float64(len(c)), err })
	c := WithCache(WithStats(source, &st), time.Minute, func() time.Time { return now })
	c.Rate("EUR")
	r, _ := c.Rate("EUR")
	assert.Equal(t, 3.0, r)
	assert.Equal(t, 1, st.Calls, "the second call should come from the cache")
	c.Rate("USDT")
	assert.Equal(t, 2, st.Calls, "another currency needs its own entry")
	now = now.Add(time.Minute)
	err = errA
	_, got := c.Rate("EUR")
	assert.ErrorIs(t, got, errA, "the entry has expired, so the failure must show")
	err = nil
	_, got = c.Rate("EUR")
	assert.NoError(t, got, "failures must not be cached")
}

func TestFallback(t *testing.T) {
	r, err := WithFallback(fixed(0, errA), fixed(2, nil)).Rate("EUR")
	assert.Equal(t, 2.0, r)
	assert.NoError(t, err)
	var st Stats
	WithFallback(fixed(1, nil), WithStats(fixed(2, nil), &st)).Rate("EUR")
	assert.Zero(t, st.Calls, "the second must only be asked when the first fails")
	_, err = WithFallback(fixed(0, errA), fixed(0, errB)).Rate("EUR")
	assert.ErrorIs(t, err, errA)
	assert.ErrorIs(t, err, errB)
}
