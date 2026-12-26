package testify

import "errors"

var ErrPercent = errors.New("percent must be from 0 to 100")

// Discount lowers a price. The discount is rounded down to whole cents, in
// favour of the shop.
func Discount(cents, percent int) (int, error) {
	if percent < 0 || percent > 100 {
		return 0, ErrPercent
	}
	return cents - cents*percent/100, nil
}
