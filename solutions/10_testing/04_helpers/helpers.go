// helpers: Less noise, better failures (one possible solution)

package helpers

import "testing"

// AssertEqual marks the test as failed if got isn't want, and lets it go on.
// The message has the form: got 1, want 2
func AssertEqual[T comparable](t testing.TB, got, want T) {
	t.Helper()
	if got != want {
		t.Errorf("got %v, want %v", got, want)
	}
}

// AssertNoError stops the test at once if there is an error.
func AssertNoError(t testing.TB, err error) {
	t.Helper()
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
}

type Store struct{ Open bool }

func (s *Store) Close() { s.Open = false }

// TempStore returns an open store that closes itself when the test is over.
func TempStore(t testing.TB) *Store {
	t.Helper()
	s := &Store{Open: true}
	t.Cleanup(s.Close)
	return s
}
