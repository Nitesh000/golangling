// slices1: Growing lists
//
// A slice is a list that can grow:
//
//	nums := []int{1, 2, 3}
//	nums = append(nums, 4)
//	nums[0]     // 1
//	nums[1:3]   // [2 3]
//	len(nums)   // 4
//
// YOUR TASK: write the three functions.
//
// Check it:  go run . check slices1
// Stuck?     go run . hint slices1

package slices1

// Evens returns the even numbers of nums, in order.
func Evens(nums []int) []int {
	var out []int
	// TODO
	return out
}

// LastN returns the last n elements, or everything if there are fewer.
func LastN(s []int, n int) []int {
	// TODO
	return nil
}

// Remove returns s without the element at index i.
func Remove(s []int, i int) []int {
	// TODO: join the part before i and the part after it.
	return nil
}
