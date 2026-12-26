// methods: Bug hunt: the bank that forgets
//
// A method is a function attached to a type. The part before the name is the
// receiver:
//
//	func (a Account) Balance() int { ... }   // acc.Balance()
//
// Customers of this bank deposit money and it disappears.
//
// YOUR TASK: find out why and fix it.
//
// Check it:  go run . check methods
// Stuck?     go run . hint methods

package methods

type Account struct {
	Owner string
	cents int
}

func (a Account) Deposit(cents int) {
	a.cents += cents
}

// Withdraw takes money out. It reports false when there isn't enough.
func (a Account) Withdraw(cents int) bool {
	if cents > a.cents {
		return false
	}
	a.cents -= cents
	return true
}

func (a Account) Balance() int {
	return a.cents
}

// PayInterest adds the given percentage to every account.
func PayInterest(accounts []Account, percent int) {
	for _, a := range accounts {
		a.Deposit(a.Balance() * percent / 100)
	}
}
