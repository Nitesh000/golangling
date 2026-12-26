// closures: Functions with a memory (one possible solution)

package closures

// Counter returns a function that returns 1, then 2, then 3, ...
func Counter() func() int {
	count := 0
	return func() int {
		count++
		return count
	}
}

// Account returns two functions sharing one hidden balance that starts at 0:
// deposit adds an amount, balance reports the total.
func Account() (deposit func(amount int), balance func() int) {
	total := 0
	deposit = func(amount int) { total += amount }
	balance = func() int { return total }
	return deposit, balance
}
