package methods

import "testing"

func TestDepositAndWithdraw(t *testing.T) {
	acc := Account{Owner: "Ada"}
	acc.Deposit(100)
	if got := acc.Balance(); got != 100 {
		t.Fatalf("balance after depositing 100 = %d. Where did the money go?", got)
	}
	if !acc.Withdraw(30) || acc.Balance() != 70 {
		t.Errorf("balance after withdrawing 30 = %d, want 70", acc.Balance())
	}
	if acc.Withdraw(1000) || acc.Balance() != 70 {
		t.Errorf("withdrawing too much must be refused; balance = %d", acc.Balance())
	}
}

func TestPayInterest(t *testing.T) {
	accounts := []Account{{Owner: "Ada", cents: 1000}, {Owner: "Bob", cents: 200}}
	PayInterest(accounts, 10)
	if a, b := accounts[0].Balance(), accounts[1].Balance(); a != 1100 || b != 220 {
		t.Errorf("balances after 10%% interest = %d and %d, want 1100 and 220", a, b)
	}
}
