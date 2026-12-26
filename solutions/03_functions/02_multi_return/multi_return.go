// multi_return: Two answers at once (one possible solution)

package multireturn

// Divide returns the quotient and the remainder of a / b. When b is 0 it
// returns 0, 0 and ok = false.
func Divide(a, b int) (quotient, remainder int, ok bool) {
	if b == 0 {
		return 0, 0, false
	}
	return a / b, a % b, true
}

// IsEven must call Divide and look only at the remainder.
func IsEven(n int) bool {
	_, r, _ := Divide(n, 2)
	return r == 0
}
