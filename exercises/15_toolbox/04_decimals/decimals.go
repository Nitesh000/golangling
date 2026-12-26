// decimals: decimal: money without tears
//
// The accounting department is angry: sums are off by a cent. The culprit is
// float64, which can't store most decimal fractions exactly.
//
// YOUR TASK: rewrite both functions with github.com/shopspring/decimal.
//
// Check it:  go run . check decimals
// Stuck?     go run . hint decimals

package decimals

import (
	"fmt"
	"strconv"
)

// Invoice multiplies unit price and quantity, adds tax in percent, and rounds
// to cents once, at the very end: Invoice("1.10", 3, "5") is "3.47" (3.465).
func Invoice(price string, qty int, taxPercent string) (string, error) {
	p, err := strconv.ParseFloat(price, 64)
	if err != nil {
		return "", err
	}
	tax, err := strconv.ParseFloat(taxPercent, 64)
	if err != nil {
		return "", err
	}
	return fmt.Sprintf("%.2f", p*float64(qty)*(1+tax/100)), nil
}

// Split divides an amount among n people (n > 0). No cent may get lost: the
// first ones pay one cent more. Split("10.00", 3) is 3.34, 3.33, 3.33.
func Split(amount string, n int) ([]string, error) {
	a, err := strconv.ParseFloat(amount, 64)
	if err != nil {
		return nil, err
	}
	out := make([]string, n)
	for i := range out {
		out[i] = fmt.Sprintf("%.2f", a/float64(n))
	}
	return out, nil
}
