package closures

import "testing"

func TestCounter(t *testing.T) {
	a, b := Counter(), Counter()
	if a == nil || b == nil {
		t.Fatal("Counter returned nil, want a function")
	}
	a()
	a()
	if got := a(); got != 3 {
		t.Errorf("third call = %d, want 3", got)
	}
	if got := b(); got != 1 {
		t.Errorf("a second counter starts at %d, want 1: counters must not share their count", got)
	}
}

func TestAccount(t *testing.T) {
	deposit, balance := Account()
	if deposit == nil || balance == nil {
		t.Fatal("Account returned nil, want two functions")
	}
	deposit(50)
	deposit(25)
	if got := balance(); got != 75 {
		t.Errorf("balance = %d, want 75", got)
	}
}
