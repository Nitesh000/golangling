package deferpanic

import (
	"fmt"
	"testing"
)

func puzzle1() (out string) {
	for i := range 3 {
		defer func() { out += fmt.Sprint(i) }()
	}
	return ""
}

func puzzle2() (out string) {
	state := "start"
	defer func(s string) { out = s }(state)
	state = "end"
	return state
}

func puzzle3() (out string) {
	defer func() { out += "!" }()
	return "result"
}

func helper() { recover() }

func puzzle4() string {
	defer func() { helper() }()
	panic("boom")
}

func puzzle5() string {
	defer func() { panic("second") }()
	panic("first")
}

func run(f func() string) (out string) {
	defer func() {
		if p := recover(); p != nil {
			out = fmt.Sprint("panic: ", p)
		}
	}()
	return f()
}

func TestPredictions(t *testing.T) {
	for _, tt := range []struct {
		name, answer string
		f            func() string
	}{
		{"puzzle1", Answer1, puzzle1}, {"puzzle2", Answer2, puzzle2}, {"puzzle3", Answer3, puzzle3},
		{"puzzle4", Answer4, puzzle4}, {"puzzle5", Answer5, puzzle5},
	} {
		t.Run(tt.name, func(t *testing.T) {
			if run(tt.f) != tt.answer {
				t.Errorf("you predicted %q, and that's not it", tt.answer)
			}
		})
	}
}
