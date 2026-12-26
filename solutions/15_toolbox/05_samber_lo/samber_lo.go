// samber_lo: lo: a Swiss army knife (one possible solution)

package samberlo

import "github.com/samber/lo"

type Sale struct {
	City  string
	Email string
	Cents int
}

// TotalByCity adds up the sales of each city.
func TotalByCity(sales []Sale) map[string]int {
	byCity := lo.GroupBy(sales, func(s Sale) string { return s.City })
	return lo.MapValues(byCity, func(list []Sale, _ string) int {
		return lo.SumBy(list, func(s Sale) int { return s.Cents })
	})
}

// Batches returns every customer's address once, in order of first appearance,
// cut into groups of at most size.
func Batches(sales []Sale, size int) [][]string {
	emails := lo.Map(sales, func(s Sale, _ int) string { return s.Email })
	return lo.Chunk(lo.Uniq(emails), size)
}
