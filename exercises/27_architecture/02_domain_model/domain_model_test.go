package domainmodel

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func eur(cents int64) Money { return NewMoney(cents, "EUR") }

func TestMoney(t *testing.T) {
	sum, err := eur(150).Add(eur(50))
	require.NoError(t, err)
	assert.Equal(t, eur(200), sum)
	_, err = eur(1).Add(NewMoney(1, "USD"))
	assert.ErrorIs(t, err, ErrCurrency)
	sum, err = Money{}.Add(eur(5))
	require.NoError(t, err)
	assert.Equal(t, eur(5), sum)
}

func TestOrder(t *testing.T) {
	var o Order
	assert.ErrorIs(t, o.Place(), ErrEmpty)
	require.NoError(t, o.AddLine("shovel", 1, eur(20_00)))
	require.NoError(t, o.AddLine("carrot", 2, eur(50)))
	require.NoError(t, o.AddLine("carrot", 3, eur(50)))
	want := []Line{{"shovel", 1, eur(20_00)}, {"carrot", 5, eur(50)}}
	assert.Equal(t, want, o.Lines())
	assert.Equal(t, eur(22_50), o.Total())

	assert.ErrorIs(t, o.AddLine("lamp", 0, eur(1)), ErrQuantity)
	assert.ErrorIs(t, o.AddLine("lamp", 1, NewMoney(1, "USD")), ErrCurrency)
	assert.ErrorIs(t, o.AddLine("ring", 1, eur(977_51)), ErrTooMuch)
	assert.Equal(t, want, o.Lines(), "refused lines must not leave traces")
	assert.Equal(t, eur(22_50), o.Total(), "refused lines must not leave traces")
	assert.NoError(t, o.AddLine("ring", 1, eur(977_50)), "exactly 1000.00 is allowed")

	require.NoError(t, o.Place())
	assert.ErrorIs(t, o.Place(), ErrPlaced)
	assert.ErrorIs(t, o.AddLine("carrot", 1, eur(0)), ErrPlaced)
}

func TestNoBackDoor(t *testing.T) {
	var o Order
	require.NoError(t, o.AddLine("carrot", 1, eur(50)))
	lines := o.Lines()
	require.Len(t, lines, 1)
	lines[0].Quantity = 1000
	assert.Equal(t, 1, o.Lines()[0].Quantity)
}
