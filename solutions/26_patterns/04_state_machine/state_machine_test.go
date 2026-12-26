package statemachine

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestHappyPath(t *testing.T) {
	o := NewOrder()
	for _, ev := range []Event{Pay, Ship, Deliver, Return} {
		require.True(t, o.Can(ev), "%s while %s", ev, o.State())
		require.NoError(t, o.Fire(ev))
	}
	assert.Equal(t, []State{New, Paid, Shipped, Delivered, Refunded}, o.History())
	o.History()[0] = "hacked"
	assert.Equal(t, New, o.History()[0], "callers can rewrite the history")
}

func TestAllTransitions(t *testing.T) {
	paths := map[State][]Event{New: {}, Paid: {Pay}, Shipped: {Pay, Ship}, Delivered: {Pay, Ship, Deliver}, Cancelled: {Cancel}, Refunded: {Pay, Cancel}}
	allowed := map[State]map[Event]State{
		New: {Pay: Paid, Cancel: Cancelled}, Paid: {Ship: Shipped, Cancel: Refunded}, Shipped: {Deliver: Delivered}, Delivered: {Return: Refunded},
	}
	for from, path := range paths {
		for _, ev := range []Event{Pay, Ship, Deliver, Cancel, Return} {
			o := NewOrder()
			for _, p := range path {
				require.NoError(t, o.Fire(p))
			}
			require.Equal(t, from, o.State())
			want, ok := allowed[from][ev]
			assert.Equal(t, ok, o.Can(ev), "Can(%s) while %s", ev, from)
			err := o.Fire(ev)
			if ok {
				assert.NoError(t, err)
				assert.Equal(t, want, o.State())
				continue
			}
			assert.ErrorIs(t, err, ErrTransition, "%s while %s", ev, from)
			assert.ErrorContains(t, err, string(from))
			assert.ErrorContains(t, err, string(ev))
			assert.Equal(t, from, o.State(), "a refused event changed the state")
		}
	}
}
