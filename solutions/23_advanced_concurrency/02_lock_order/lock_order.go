// lock_order: Bug hunt: the frozen bank (one possible solution)

package lockorder

import (
	"errors"
	"sync"
	"time"
)

var ErrNoMoney = errors.New("not enough money")

type Account struct {
	ID      int // unique
	mu      sync.Mutex
	balance int
}

func NewAccount(id, balance int) *Account { return &Account{ID: id, balance: balance} }

func (a *Account) Balance() int {
	a.mu.Lock()
	defer a.mu.Unlock()
	return a.balance
}

func Transfer(from, to *Account, amount int) error {
	if from.ID == to.ID {
		if from.Balance() < amount {
			return ErrNoMoney
		}
		return nil
	}
	first, second := from, to
	if second.ID < first.ID {
		first, second = second, first
	}
	first.mu.Lock()
	defer first.mu.Unlock()
	time.Sleep(10 * time.Microsecond) // checking the signature
	second.mu.Lock()
	defer second.mu.Unlock()
	if from.balance < amount {
		return ErrNoMoney
	}
	from.balance -= amount
	to.balance += amount
	return nil
}
