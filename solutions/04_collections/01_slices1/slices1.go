// slices1: Growing lists (one possible solution)

package slices1

// Evens returns the even numbers of nums, in order.
func Evens(nums []int) []int {
	var out []int
	for _, n := range nums {
		if n%2 == 0 {
			out = append(out, n)
		}
	}
	return out
}

// LastN returns the last n elements, or everything if there are fewer.
func LastN(s []int, n int) []int {
	n = min(n, len(s))
	return s[len(s)-n:]
}

// Remove returns s without the element at index i.
func Remove(s []int, i int) []int {
	out := append([]int{}, s[:i]...) // a fresh slice, so the caller's stays intact
	return append(out, s[i+1:]...)
}
