package memorymodel

import (
	"hash/fnv"
	"strings"
	"testing"
)

func hash(s string) uint64 {
	h := fnv.New64a()
	h.Write([]byte(strings.ToLower(strings.TrimSpace(s))))
	return h.Sum64()
}

func TestAnswers(t *testing.T) {
	for _, tt := range []struct {
		name, answer, why string
		want              uint64
	}{
		{"1 a plain flag", Answer1, "is anything synchronised here?", 0xd1c77c732d4cdc9d},
		{"2 receiving", Answer2, "what happens first, the send or the receive?", 0xc3be3abaf069315b},
		{"3 sending unbuffered", Answer3, "can this send finish before somebody receives?", 0x8e19f1ceccdb61db},
		{"4 sending with a buffer", Answer4, "can this send finish before somebody receives?", 0x6630c7b7780d2219},
		{"5 an atomic flag", Answer5, "what does the memory model say about atomics?", 0xda22888e62e3cb5b},
		{"6 waiting for an hour", Answer6, "does Sleep synchronise anything?", 0xbc6888bfe26c54cd},
		{"7 starting a goroutine", Answer7, "what comes first, x = 1 or the go statement?", 0x1524301a532f0fdb},
		{"8 a mutex", Answer8, "which of the two gets the lock first?", 0x35519e0f3c87a1e9},
	} {
		t.Run(tt.name, func(t *testing.T) {
			a := strings.ToLower(strings.TrimSpace(tt.answer))
			ok := false
			for i := 1; i <= 4; i++ { // the hashes differ, so equal answers don't show
				h := fnv.New64a()
				h.Write([]byte(a + strings.Repeat(" ", i) + a))
				ok = ok || h.Sum64() == tt.want
			}
			if !ok {
				t.Errorf("%q isn't right: %s", tt.answer, tt.why)
			}
		})
	}
}
