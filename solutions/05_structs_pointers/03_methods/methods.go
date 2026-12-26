// methods: Bug hunt: the bank that forgets (one possible solution)

package methods

type Account struct {
	Owner string
	cents int
}

func (a *Account) Deposit(cents int) {
	a.cents += cents
}

// Withdraw takes money out. It reports false when there isn't enough.
func (a *Account) Withdraw(cents int) bool {
	if cents > a.cents {
		return false
	}
	a.cents -= cents
	return true
}

func (a *Account) Balance() int {
	return a.cents
}

// PayInterest adds the given percentage to every account.
func PayInterest(accounts []Account, percent int) {
	for i := range accounts {
		a := &accounts[i] // the real element, not a copy
		a.Deposit(a.Balance() * percent / 100)
	}
}
