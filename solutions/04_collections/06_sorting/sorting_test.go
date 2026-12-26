package sorting

import (
	"slices"
	"testing"
)

func TestRank(t *testing.T) {
	got := []Player{{"Cleo", 50}, {"Ada", 90}, {"Bob", 50}, {"Dan", 70}}
	Rank(got)
	want := []Player{{"Ada", 90}, {"Dan", 70}, {"Bob", 50}, {"Cleo", 50}}
	if !slices.Equal(got, want) {
		t.Errorf("Rank gives\n  %v, want\n  %v", got, want)
	}
}

func TestNames(t *testing.T) {
	got := Names(map[string]int{"Zoe": 1, "Ada": 2, "Max": 3, "Bob": 4})
	if want := []string{"Ada", "Bob", "Max", "Zoe"}; !slices.Equal(got, want) {
		t.Errorf("Names = %v, want %v", got, want)
	}
}
