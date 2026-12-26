package netquiz

import (
	"hash/fnv"
	"slices"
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
		want         []uint64
	}{
		{"1 borders", Answer1, []uint64{0x8b35907b5589afa}},
		{"2 below QUIC", Answer2, []uint64{0x4c8ba3193dfc9564}},
		{"3 many requests", Answer3, []uint64{0xaf63af4c8601a015, 0xf39228cb0d81c304, 0x6089ac1827cd4c03}},
		{"4 open files", Answer4, []uint64{0x3da8c16d0c24ecd, 0x10f2dcb841372d0c, 0x616c4d47408f285e, 0xc7f597ea639b1b59}},
		{"5 macOS", Answer5, []uint64{0xc973fca418be6afd}},
		{"6 IPv6", Answer6, []uint64{0xf5216183ea912259}},
		{"7 thread", Answer7, []uint64{0x8b35907b5589afa}},
	} {
		t.Run(tt.name, func(t *testing.T) {
			if !slices.Contains(tt.want, hash(tt.answer)) {
				t.Errorf("%q isn't right", tt.answer)
			}
		})
	}
}
