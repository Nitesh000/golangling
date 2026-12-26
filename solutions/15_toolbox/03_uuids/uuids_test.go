package uuids

import (
	"testing"

	"github.com/google/uuid"
)

func TestNewID(t *testing.T) {
	last := ""
	for range 100 {
		s, err := NewID()
		id, perr := uuid.Parse(s)
		if err != nil || perr != nil || id.Version() != 7 {
			t.Fatalf("NewID = %q, %v, want a version 7 UUID", s, err)
		}
		if s <= last {
			t.Fatalf("%s should sort after %s", s, last)
		}
		last = s
	}
}

func TestNormalize(t *testing.T) {
	want := "6ba7b810-9dad-11d1-80b4-00c04fd430c8"
	for _, in := range []string{want, "6BA7B810-9DAD-11D1-80B4-00C04FD430C8", "{6ba7b810-9dad-11d1-80b4-00c04fd430c8}", "6ba7b8109dad11d180b400c04fd430c8"} {
		if got, err := Normalize(in); got != want || err != nil {
			t.Errorf("Normalize(%q) = %q, %v, want %q", in, got, err, want)
		}
	}
	if _, err := Normalize("not-an-id"); err == nil {
		t.Error("nonsense was accepted as a UUID")
	}
}

func TestForEmail(t *testing.T) {
	a, b, c := ForEmail("ada@example.com"), ForEmail(" Ada@Example.com "), ForEmail("bob@example.com")
	if a == "" || a != b {
		t.Errorf("the same address gave %q and %q", a, b)
	}
	if a == c {
		t.Error("different addresses gave the same ID")
	}
}
