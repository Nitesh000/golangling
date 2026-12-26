// break_continue: Bug hunt: the cashier
//
// This code compiles but gives wrong answers. Welcome to your first bug hunt!
//
// YOUR TASK: make both functions do what their comments say.
//
// Check it:  go run . check break_continue
// Stuck?     go run . hint break_continue

package breakcontinue

// Total adds up prices. Negative prices are refunds and are skipped. A price
// of 0 means the customer is done: nothing after it counts.
func Total(prices []int) int {
	total := 0
	for _, p := range prices {
		if p < 0 {
			break
		}
		if p == 0 {
			continue
		}
		total += p
	}
	return total
}

// FindSeat returns the row and column of the first free seat, reading row by
// row, or -1, -1 when the plane is full.
func FindSeat(free [][]bool) (row, col int) {
	row, col = -1, -1
	for r := range free {
		for c := range free[r] {
			if free[r][c] {
				row, col = r, c
				break
			}
		}
	}
	return row, col
}
