package ui

import "testing"

func TestProseWrapsInsideCode(t *testing.T) {
	got := Prose("Copy it with `docker run image` and then go on.", 22)
	want := "Copy it with docker\nrun image and then go\non."
	if got != want {
		t.Errorf("got\n%s\nwant\n%s", got, want)
	}
}
