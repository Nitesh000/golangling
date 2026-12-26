package ifaceeface

import (
	"fmt"
	"testing"
	"unsafe"
)

// Sizes are for 64-bit computers.
func puzzle1() any {
	var box any = [1000]int{}
	return unsafe.Sizeof(box)
}

func puzzle2() any {
	var p *int
	var box any = p
	return box == nil
}

func puzzle3() any {
	var a, b any = int(1), int64(1)
	return a == b
}

func puzzle4() any {
	var a, b any = []int{1}, []int{1}
	return a == b
}

func puzzle5() any {
	n := 1
	var a, b any = &n, &n
	n = 2
	return a == b
}

func run(f func() any) (out string) {
	defer func() {
		if recover() != nil {
			out = "panic"
		}
	}()
	return fmt.Sprint(f())
}

func TestPredictions(t *testing.T) {
	for _, tt := range []struct {
		name, answer string
		f            func() any
	}{
		{"puzzle1", Answer1, puzzle1}, {"puzzle2", Answer2, puzzle2}, {"puzzle3", Answer3, puzzle3},
		{"puzzle4", Answer4, puzzle4}, {"puzzle5", Answer5, puzzle5},
	} {
		t.Run(tt.name, func(t *testing.T) {
			if tt.name == "puzzle1" && unsafe.Sizeof(uintptr(0)) != 8 {
				t.Skip("this isn't a 64-bit computer")
			}
			if run(tt.f) != tt.answer {
				t.Errorf("you predicted %q, and that's not it. What are the type and the data word?", tt.answer)
			}
		})
	}
}
