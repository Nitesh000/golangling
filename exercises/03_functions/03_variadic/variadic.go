// variadic: As many as you like
//
// fmt.Println takes as many arguments as you like. You can write functions
// like that too, with three dots before the last type. Inside the function
// the parameter is a list:
//
//	for _, n := range nums { ... }   // n is each value in turn
//
// YOUR TASK: write Sum, then write Average by calling Sum.
//
// Check it:  go run . check variadic
// Stuck?     go run . hint variadic

package variadic

// Sum adds all its arguments. Sum() is 0.
func Sum() int {
	// TODO: accept any number of ints
	return 0
}

// Average returns the mean of nums, or 0 when there are none.
func Average(nums ...int) float64 {
	// TODO: call Sum. len(nums) is how many there are.
	return 0
}
