package scope

import "testing"

func puzzle1() int {
	x := 1
	{
		x := 5
		x++
	}
	return x
}

func puzzle2() int {
	x := 1
	{
		x = 5
	}
	return x
}

func puzzle3() int {
	x, y := 10, 0
	if x := x + 1; x > 10 {
		y = x + 2
	}
	return y
}

func TestPredictions(t *testing.T) {
	check := func(name string, answer, actual int) {
		t.Run(name, func(t *testing.T) {
			if answer != actual {
				t.Errorf("you predicted %d, and that's not it. Step through %s once more.", answer, name)
			}
		})
	}
	check("puzzle1", Answer1, puzzle1())
	check("puzzle2", Answer2, puzzle2())
	check("puzzle3", Answer3, puzzle3())
}
