package helpers

import (
	"errors"
	"fmt"
	"testing"
)

// recorder pretends to be a test and notes what happens to it.
type recorder struct {
	testing.TB
	helper, errored, fatal bool
	msg                    string
	cleanups               []func()
}

func (r *recorder) Helper()                      { r.helper = true }
func (r *recorder) Errorf(f string, args ...any) { r.errored, r.msg = true, fmt.Sprintf(f, args...) }
func (r *recorder) Error(args ...any)            { r.errored, r.msg = true, fmt.Sprint(args...) }
func (r *recorder) Fatalf(f string, args ...any) { r.fatal, r.msg = true, fmt.Sprintf(f, args...) }
func (r *recorder) Fatal(args ...any)            { r.fatal, r.msg = true, fmt.Sprint(args...) }
func (r *recorder) Cleanup(f func())             { r.cleanups = append(r.cleanups, f) }

func TestAssertEqual(t *testing.T) {
	r := &recorder{}
	AssertEqual(r, "a", "a")
	if r.errored || r.fatal {
		t.Error("equal values must not fail the test")
	}
	AssertEqual(r, 1, 2)
	if !r.errored || r.fatal || r.msg != "got 1, want 2" {
		t.Errorf("for 1 and 2: Errorf called = %t, Fatal called = %t, message %q", r.errored, r.fatal, r.msg)
	}
	if !r.helper {
		t.Error("t.Helper() is missing")
	}
}

func TestAssertNoError(t *testing.T) {
	r := &recorder{}
	AssertNoError(r, nil)
	if r.errored || r.fatal {
		t.Error("nil must not fail the test")
	}
	AssertNoError(r, errors.New("boom"))
	if !r.fatal {
		t.Error("an error must stop the test")
	}
}

func TestTempStore(t *testing.T) {
	r := &recorder{}
	s := TempStore(r)
	if !s.Open {
		t.Fatal("the store should be open")
	}
	for _, f := range r.cleanups {
		f()
	}
	if s.Open {
		t.Error("the store is still open after the test")
	}
}
