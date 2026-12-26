// decimals: decimal: money without tears (one possible solution)

package decimals

import "github.com/shopspring/decimal"

// Invoice multiplies unit price and quantity, adds tax in percent, and rounds
// to cents once, at the very end: Invoice("1.10", 3, "5") is "3.47" (3.465).
func Invoice(price string, qty int, taxPercent string) (string, error) {
	p, err := decimal.NewFromString(price)
	if err != nil {
		return "", err
	}
	tax, err := decimal.NewFromString(taxPercent)
	if err != nil {
		return "", err
	}
	net := p.Mul(decimal.NewFromInt(int64(qty)))
	total := net.Add(net.Mul(tax).Shift(-2)) // Shift(-2) divides by 100, exactly
	return total.StringFixed(2), nil
}

// Split divides an amount among n people (n > 0). No cent may get lost: the
// first ones pay one cent more. Split("10.00", 3) is 3.34, 3.33, 3.33.
func Split(amount string, n int) ([]string, error) {
	total, err := decimal.NewFromString(amount)
	if err != nil {
		return nil, err
	}
	people := decimal.NewFromInt(int64(n))
	share := total.Div(people).Truncate(2)
	rest := total.Sub(share.Mul(people))
	cent := decimal.New(1, -2)
	out := make([]string, n)
	for i := range out {
		s := share
		if rest.GreaterThanOrEqual(cent) {
			s = s.Add(cent)
			rest = rest.Sub(cent)
		}
		out[i] = s.StringFixed(2)
	}
	return out, nil
}
