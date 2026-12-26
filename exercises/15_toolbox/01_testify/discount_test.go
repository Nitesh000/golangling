// testify: testify: assertions that read well
//
// testify is the most used third-party package in Go. It turns three lines of
// if and Errorf into one:
//
//	got, err := Discount(1000, 10)
//	require.NoError(t, err)
//	assert.Equal(t, 900, got)
//
// YOUR TASK: test Discount with testify and catch the planted bugs.
//
// Check it:  go run . check testify
// Stuck?     go run . hint testify

package testify

import (
	"testing"

	"github.com/stretchr/testify/require"
)

func TestDiscount(t *testing.T) {
	_, err := Discount(1000, 10)
	require.NoError(t, err)
	// TODO: check the result, and more cases
}
