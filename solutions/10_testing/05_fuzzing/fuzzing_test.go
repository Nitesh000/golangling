package fuzzing

import (
	"strings"
	"testing"
)

func FuzzRoundTrip(f *testing.F) {
	for _, s := range []string{"", "aaab", "a", "aa11", "7", "héé", "世世界", "a:b", "\xff\xff", strings.Repeat("x", 1000)} {
		f.Add(s)
	}
	f.Fuzz(func(t *testing.T, s string) {
		enc := Encode(s)
		if got := Decode(enc); got != s {
			t.Errorf("Encode(%q) = %q, and decoding that gives %q", s, enc, got)
		}
	})
}

func TestStillCompresses(t *testing.T) {
	if n := len(Encode(strings.Repeat("x", 1000))); n > 20 {
		t.Errorf("1000 x encoded to %d bytes. The point is to make it shorter!", n)
	}
}
