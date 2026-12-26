// for_loops: One loop to rule them all (one possible solution)

package forloops

// SumTo adds all whole numbers from 1 to n: SumTo(4) is 1+2+3+4 = 10.
func SumTo(n int) int {
	sum := 0
	for i := 1; i <= n; i++ {
		sum += i
	}
	return sum
}

// Halvings counts how often n can be halved (whole-number division) until it
// reaches 1: 8 -> 4 -> 2 -> 1 is 3 times.
func Halvings(n int) int {
	count := 0
	for n > 1 {
		n /= 2
		count++
	}
	return count
}
