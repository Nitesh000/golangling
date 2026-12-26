// lock_order: Bug hunt: the frozen bank
//
// Every few days this bank stops completely. All goroutines wait and nobody
// moves: a deadlock. (Its restless cousin is the livelock: everybody politely
// steps aside again and again, everything moves, and still nothing happens. You
// get one if you replace the locks here by TryLock in a loop.)
//
// `kill -QUIT` prints the stack of all goroutines of a Go program. There you
// would see lots of them in sync.(*Mutex).Lock.
//
// YOUR TASK: make a deadlock impossible, but keep one lock per account.
//
// Check it:  go run . check lock_order
// Stuck?     go run . hint lock_order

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
	from.mu.Lock()
	defer from.mu.Unlock()
	time.Sleep(10 * time.Microsecond) // checking the signature
	to.mu.Lock()
	defer to.mu.Unlock()
	if from.balance < amount {
		return ErrNoMoney
	}
	from.balance -= amount
	to.balance += amount
	return nil
}
