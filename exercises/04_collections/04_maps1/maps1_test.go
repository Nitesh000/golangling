package maps1

import (
	"maps"
	"testing"
)

func TestLookup(t *testing.T) {
	book := map[string]string{"Ada": "555-1", "Ghost": ""}
	for name, want := range map[string]string{"Ada": "555-1", "Bob": "unknown", "Ghost": ""} {
		if got := Lookup(book, name); got != want {
			t.Errorf("Lookup(%q) = %q, want %q", name, got, want)
		}
	}
}

func TestWordCount(t *testing.T) {
	got := WordCount([]string{"go", "is", "go"})
	if want := map[string]int{"go": 2, "is": 1}; !maps.Equal(got, want) {
		t.Errorf("WordCount = %v, want %v", got, want)
	}
}

func TestRename(t *testing.T) {
	book := map[string]string{"Bob": "555-2"}
	if !Rename(book, "Bob", "Robert") || book["Robert"] != "555-2" || len(book) != 1 {
		t.Errorf("after renaming Bob to Robert the book is %v", book)
	}
	if Rename(book, "Nobody", "X") || len(book) != 1 {
		t.Errorf("renaming a missing entry must return false and change nothing; book is %v", book)
	}
}
