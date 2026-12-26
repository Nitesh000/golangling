// variadic: As many as you like (one possible solution)

package variadic

// Sum adds all its arguments. Sum() is 0.
func Sum(nums ...int) int {
	total := 0
	for _, n := range nums {
		total += n
	}
	return total
}

// Average returns the mean of nums, or 0 when there are none.
func Average(nums ...int) float64 {
	if len(nums) == 0 {
		return 0
	}
	return float64(Sum(nums...)) / float64(len(nums))
}
