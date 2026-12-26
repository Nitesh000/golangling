// errors1: Things go wrong
//
// A function that can fail returns an error as its last result:
//
//	n, err := strconv.Atoi("12x")
//	if err != nil {
//		return err       // deal with it right away
//	}
//
// YOUR TASK: write ParseAge. It turns text into an age and returns
//
//	an error whose text contains the bad input when it isn't a number
//	the error "age can't be negative" for negative numbers
//	an error for ages above 150
//
// Return 0 as the age whenever there is an error.
//
// Check it:  go run . check errors1
// Stuck?     go run . hint errors1

package errors1

import "strconv"

func ParseAge(s string) (int, error) {
	// TODO
	n, _ := strconv.Atoi(s)
	return n, nil
}
