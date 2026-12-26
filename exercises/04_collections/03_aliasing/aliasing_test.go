package aliasing

import (
	"slices"
	"testing"
)

func TestReversed(t *testing.T) {
	songs := []string{"a", "b", "c"}
	got := Reversed(songs)
	if !slices.Equal(got, []string{"c", "b", "a"}) {
		t.Errorf("Reversed = %v, want [c b a]", got)
	}
	if !slices.Equal(songs, []string{"a", "b", "c"}) {
		t.Errorf("the original playlist changed to %v", songs)
	}
}

func TestExtend(t *testing.T) {
	base := make([]string, 0, 10) // room for more, as after many appends
	base = append(base, "intro")
	rock := Extend(base, "rock")
	jazz := Extend(base, "jazz")
	if rock[1] != "rock" || jazz[1] != "jazz" {
		t.Errorf("rock mix = %v, jazz mix = %v: the second mix overwrote the first", rock, jazz)
	}
}
