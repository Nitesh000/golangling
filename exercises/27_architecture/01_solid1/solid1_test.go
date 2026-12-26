package solid1

import (
	"errors"
	"testing"

	"github.com/stretchr/testify/assert"
)

var errUnknown = errors.New("unknown product")

// priceList is all a test should have to write.
type priceList map[string]int

func (l priceList) Price(p string) (int, error) {
	if price, ok := l[p]; ok {
		return price, nil
	}
	return 0, errUnknown
}

var shop = priceList{"shovel": 2000, "carrot": 50}

func TestCheckout(t *testing.T) {
	basket := []string{"shovel", "carrot", "carrot"}
	total, err := Checkout(shop, basket)
	assert.NoError(t, err)
	assert.Equal(t, 2100, total)

	total, _ = Checkout(shop, basket, Percent(20), Coupon(500))
	assert.Equal(t, 1180, total, "first 20 percent, then the coupon")
	total, _ = Checkout(shop, []string{"carrot"}, Coupon(500))
	assert.Equal(t, 0, total, "nobody gets money back")
	_, err = Checkout(shop, []string{"unicorn"})
	assert.ErrorIs(t, err, errUnknown)
}

func TestNewDiscountWithoutChangingCheckout(t *testing.T) {
	roundDown := func(total int) int { return total / 100 * 100 }
	total, err := Checkout(shop, []string{"shovel", "carrot"}, roundDown)
	assert.NoError(t, err)
	assert.Equal(t, 2000, total)
}
