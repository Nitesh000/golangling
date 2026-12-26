package arrays

import "testing"

func puzzle1() int {
	a := [3]int{1, 2, 3}
	b := a
	b[0] = 99
	return a[0]
}

func puzzle2() int {
	a := []int{1, 2, 3}
	b := a
	b[0] = 99
	return a[0]
}

func puzzle3() int {
	s := []int{1, 2, 3}
	for _, v := range s {
		v *= 10
		_ = v
	}
	return s[0]
}

func puzzle4() int {
	s := []int{1, 2, 3}
	firstTwo := s[:2]
	firstTwo = append(firstTwo, 77)
	_ = firstTwo
	return s[2]
}

func TestPredictions(t *testing.T) {
	check := func(name string, answer, actual int) {
		t.Run(name, func(t *testing.T) {
			if answer != actual {
				t.Errorf("you predicted %d, and that's not it. Is the data copied or shared?", answer)
			}
		})
	}
	check("puzzle1", Answer1, puzzle1())
	check("puzzle2", Answer2, puzzle2())
	check("puzzle3", Answer3, puzzle3())
	check("puzzle4", Answer4, puzzle4())
}
