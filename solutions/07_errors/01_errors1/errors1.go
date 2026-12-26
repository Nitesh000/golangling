// errors1: Things go wrong (one possible solution)

package errors1

import (
	"errors"
	"fmt"
	"strconv"
)

func ParseAge(s string) (int, error) {
	n, err := strconv.Atoi(s)
	if err != nil {
		return 0, fmt.Errorf("%q is not a number", s)
	}
	if n < 0 {
		return 0, errors.New("age can't be negative")
	}
	if n > 150 {
		return 0, fmt.Errorf("nobody is %d years old", n)
	}
	return n, nil
}
