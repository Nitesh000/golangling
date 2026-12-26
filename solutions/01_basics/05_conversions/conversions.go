// conversions: No silent mixing (one possible solution)

package conversions

import "strconv"

// Average returns sum divided by count, with decimals: Average(7, 2) is 3.5.
func Average(sum, count int) float64 {
	return float64(sum) / float64(count)
}

// Label returns text such as "Room 101".
func Label(number int) string {
	return "Room " + strconv.Itoa(number)
}
