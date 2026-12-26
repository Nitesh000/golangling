// atm: Checkpoint: the cash machine
//
// Checkpoint! Build a cash machine that explains exactly why it says no.
//
// YOUR TASK: write Withdraw. It returns the new balance or
//
//	ErrBlocked     when the PIN was wrong 3 times in a row (now or earlier).
//	               The third wrong try itself already returns ErrBlocked, and
//	               a blocked card stays blocked, even with the right PIN.
//	ErrWrongPIN    for the first and second wrong PIN. The right PIN sets the
//	               count back to zero.
//	*FundsError    when the balance is too low; it says how much was needed
//	               and how much there is: "need 100, have 40".
//
// On any error the balance stays unchanged and the returned number is 0.
//
// Check it:  go run . check atm
// Stuck?     go run . hint atm

package atm

import "errors"

var (
	ErrWrongPIN = errors.New("wrong PIN")
	ErrBlocked  = errors.New("card blocked")
)

type FundsError struct{ Need, Have int }

func (e *FundsError) Error() string {
	return "TODO"
}

type ATM struct {
	pin     string
	balance int
	wrong   int // wrong PINs in a row
}

func New(pin string, balance int) *ATM { return &ATM{pin: pin, balance: balance} }

func (a *ATM) Withdraw(pin string, amount int) (int, error) {
	// TODO
	return 0, nil
}
