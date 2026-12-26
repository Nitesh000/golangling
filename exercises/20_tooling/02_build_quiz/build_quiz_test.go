package buildquiz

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
		name, answer string
		want         uint64
	}{
		{"1 processor", Answer1, 0x93d190a7bd9b8cb7},
		{"2 without C", Answer2, 0x326e806687e9b6d3},
		{"3 version stamp", Answer3, 0x7d04207b4982ea0},
		{"4 compiler decisions", Answer4, 0x7d05707b498524f},
		{"5 small functions", Answer5, 0x479cdb11b2b897c7},
		{"6 generated code", Answer6, 0xfd5a0e44a50dc82e},
	} {
		t.Run(tt.name, func(t *testing.T) {
			if hash(tt.answer) != tt.want {
				t.Errorf("%q isn't right", tt.answer)
			}
		})
	}
}
