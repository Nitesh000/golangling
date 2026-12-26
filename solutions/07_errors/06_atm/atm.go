// atm: Checkpoint: the cash machine (one possible solution)

package atm

import (
	"errors"
	"fmt"
)

var (
	ErrWrongPIN = errors.New("wrong PIN")
	ErrBlocked  = errors.New("card blocked")
)

type FundsError struct{ Need, Have int }

func (e *FundsError) Error() string {
	return fmt.Sprintf("need %d, have %d", e.Need, e.Have)
}

type ATM struct {
	pin     string
	balance int
	wrong   int // wrong PINs in a row
}

func New(pin string, balance int) *ATM { return &ATM{pin: pin, balance: balance} }

func (a *ATM) Withdraw(pin string, amount int) (int, error) {
	if a.wrong >= 3 {
		return 0, ErrBlocked
	}
	if pin != a.pin {
		a.wrong++
		if a.wrong >= 3 {
			return 0, ErrBlocked
		}
		return 0, ErrWrongPIN
	}
	a.wrong = 0
	if amount > a.balance {
		return 0, &FundsError{Need: amount, Have: a.balance}
	}
	a.balance -= amount
	return a.balance, nil
}
