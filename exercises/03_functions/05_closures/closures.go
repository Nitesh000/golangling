// closures: Functions with a memory
//
// A closure is a function that remembers variables from where it was made.
// Every call of the outer function creates a fresh set.
//
// YOUR TASK: write Counter and Account.
//
// Check it:  go run . check closures
// Stuck?     go run . hint closures

package closures

// Counter returns a function that returns 1, then 2, then 3, ...
func Counter() func() int {
	// TODO
	return nil
}

// Account returns two functions sharing one hidden balance that starts at 0:
// deposit adds an amount, balance reports the total.
func Account() (deposit func(amount int), balance func() int) {
	// TODO
	return nil, nil
}
