package atm

import (
	"errors"
	"testing"
)

func TestHappy(t *testing.T) {
	a := New("1234", 100)
	if got, err := a.Withdraw("1234", 30); got != 70 || err != nil {
		t.Errorf("Withdraw 30 of 100 = %d, %v, want 70, nil", got, err)
	}
	if got, err := a.Withdraw("1234", 70); got != 0 || err != nil {
		t.Errorf("Withdraw the remaining 70 = %d, %v, want 0, nil", got, err)
	}
}

func TestFunds(t *testing.T) {
	a := New("1234", 40)
	_, err := a.Withdraw("1234", 100)
	var fe *FundsError
	if !errors.As(err, &fe) {
		t.Fatalf("err = %v, want a *FundsError", err)
	}
	if fe.Error() != "need 100, have 40" {
		t.Errorf("text = %q, want %q", fe, "need 100, have 40")
	}
	if got, _ := a.Withdraw("1234", 40); got != 0 {
		t.Errorf("the failed attempt changed the balance")
	}
}

func TestPIN(t *testing.T) {
	a := New("1234", 100)
	try := func(pin string, want error) {
		t.Helper()
		if _, err := a.Withdraw(pin, 1); !errors.Is(err, want) {
			t.Fatalf("Withdraw with PIN %s: err = %v, want %v", pin, err, want)
		}
	}
	try("0000", ErrWrongPIN)
	try("0000", ErrWrongPIN)
	try("1234", nil) // resets the count
	try("0000", ErrWrongPIN)
	try("0000", ErrWrongPIN)
	try("0000", ErrBlocked)
	try("1234", ErrBlocked)
}
