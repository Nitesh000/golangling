// helpers: Less noise, better failures
//
// Test code deserves good tools as well. These helpers get a testing.TB, which
// both tests and benchmarks satisfy.
//
// YOUR TASK: write the helpers. (Our test passes in a recorder that watches
// which methods you call.)
//
// Check it:  go run . check helpers
// Stuck?     go run . hint helpers

package helpers

import "testing"

// AssertEqual marks the test as failed if got isn't want, and lets it go on.
// The message has the form: got 1, want 2
func AssertEqual[T comparable](t testing.TB, got, want T) {
	// TODO
}

// AssertNoError stops the test at once if there is an error.
func AssertNoError(t testing.TB, err error) {
	// TODO
}

type Store struct{ Open bool }

func (s *Store) Close() { s.Open = false }

// TempStore returns an open store that closes itself when the test is over.
func TempStore(t testing.TB) *Store {
	// TODO
	return &Store{}
}
