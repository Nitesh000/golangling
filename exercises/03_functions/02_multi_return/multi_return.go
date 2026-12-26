// multi_return: Two answers at once
//
// Go functions can return several values. A last result called ok says whether
// the others mean anything:
//
//	q, r, ok := Divide(7, 2)
//	_, r, _ := Divide(7, 2)   // _ throws a result away
//
// YOUR TASK: finish Divide and use it in IsEven.
//
// Check it:  go run . check multi_return
// Stuck?     go run . hint multi_return

package multireturn

// Divide returns the quotient and the remainder of a / b. When b is 0 it
// returns 0, 0 and ok = false.
func Divide(a, b int) (quotient, remainder int, ok bool) {
	// TODO
	return 0, 0, false
}

// IsEven must call Divide and look only at the remainder.
func IsEven(n int) bool {
	// TODO
	return false
}
