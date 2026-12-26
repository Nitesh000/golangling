// conversions: No silent mixing
//
// Go never mixes types behind your back. An int and a float64 can't even be
// added without an explicit conversion:
//
//	var n int = 3
//	x := float64(n) * 1.5
//
// YOUR TASK: make both functions work.
//
// Check it:  go run . check conversions
// Stuck?     go run . hint conversions

package conversions

// Average returns sum divided by count, with decimals: Average(7, 2) is 3.5.
func Average(sum, count int) float64 {
	return sum / count
}

// Label returns text such as "Room 101".
func Label(number int) string {
	return "Room " + number
}
