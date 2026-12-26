package stackheap

import "testing"

type point struct{ x, y, z int }

//go:noinline
func byValue(n int) point { return point{n, n, n} }

//go:noinline
func byPointer(n int) *point { return &point{n, n, n} }

//go:noinline
func sum(p *point) int { return p.x + p.y + p.z }

//go:noinline
func pointerDown(n int) int {
	p := point{n, n, n}
	return sum(&p)
}

var global any

//go:noinline
func intoInterface(n int) { global = n }

//go:noinline
func someSlice(n int) []int { return make([]int, n) }

var (
	sinkPoint point
	sinkPtr   *point
	sinkInt   int
	sinkSlice []int
)

func TestPredictions(t *testing.T) {
	n := 1000
	for _, tt := range []struct {
		name   string
		answer int
		f      func()
	}{
		{"1 byValue", Answer1, func() { sinkPoint = byValue(n) }},
		{"2 byPointer", Answer2, func() { sinkPtr = byPointer(n) }},
		{"3 pointerDown", Answer3, func() { sinkInt = pointerDown(n) }},
		{"4 intoInterface", Answer4, func() { intoInterface(n) }},
		{"5 someSlice", Answer5, func() { sinkSlice = someSlice(n) }},
	} {
		t.Run(tt.name, func(t *testing.T) {
			if got := int(testing.AllocsPerRun(100, tt.f)); got != tt.answer {
				t.Errorf("you predicted %d, and that's not it. Who can still use the value after the return?", tt.answer)
			}
		})
	}
}
