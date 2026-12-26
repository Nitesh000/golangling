package toolquiz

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
		{"1 wrong Printf verb", Answer1, 0x7a51ae9aad8aa8bc},
		{"2 stop at a line", Answer2, 0xcab93c18f47ccf21},
		{"3 busy CPU", Answer3, 0xf6df2336a75f0c80},
		{"4 pauses over time", Answer4, 0xdec59ea6c4eb9aee},
		{"5 security problems", Answer5, 0x351e846f7c292078},
		{"6 two modules", Answer6, 0xf93f21ca66d5874c},
		{"7 many linters", Answer7, 0xc8731d381406f393},
		{"8 lost counts", Answer8, 0x6de0021fd211f338},
	} {
		t.Run(tt.name, func(t *testing.T) {
			if hash(tt.answer) != tt.want {
				t.Errorf("%q isn't the best tool here", tt.answer)
			}
		})
	}
}
