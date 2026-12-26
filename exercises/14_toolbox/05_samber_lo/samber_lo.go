// samber_lo: lo: a Swiss army knife
//
// You wrote Map, Filter and Reduce yourself in the generics chapter. In real
// projects people often use github.com/samber/lo, which has dozens of these.
// Use it where it makes code clearer; a plain loop is still fine Go.
//
// YOUR TASK: write both functions, each with a few lo calls and no loops.
//
// Check it:  go run . check samber_lo
// Stuck?     go run . hint samber_lo

package samberlo

type Sale struct {
	City  string
	Email string
	Cents int
}

// TotalByCity adds up the sales of each city.
func TotalByCity(sales []Sale) map[string]int {
	// TODO
	return nil
}

// Batches returns every customer's address once, in order of first appearance,
// cut into groups of at most size.
func Batches(sales []Sale, size int) [][]string {
	// TODO
	return nil
}
