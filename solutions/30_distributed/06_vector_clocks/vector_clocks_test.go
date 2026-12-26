package vectorclocks

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestTick(t *testing.T) {
	a := Clock{"ada": 1}
	b := a.Tick("ada").Tick("bob")
	assert.Equal(t, Clock{"ada": 2, "bob": 1}, b)
	assert.Equal(t, Clock{"ada": 1}, a, "the old clock must not change")
	assert.Equal(t, Clock{"ada": 1}, Clock(nil).Tick("ada"))
}

func TestCompare(t *testing.T) {
	for _, tt := range []struct {
		a, b Clock
		want Order
	}{
		{Clock{"ada": 1}, Clock{"ada": 2}, Before},
		{Clock{"ada": 2, "bob": 1}, Clock{"ada": 2}, After},
		{Clock{"ada": 1}, Clock{"bob": 1}, Concurrent},
		{Clock{"ada": 2, "bob": 1}, Clock{"ada": 1, "bob": 2}, Concurrent},
		{Clock{"ada": 1}, Clock{"ada": 1, "bob": 0}, Same},
		{nil, nil, Same},
		{nil, Clock{"ada": 1}, Before},
	} {
		assert.Equal(t, tt.want, Compare(tt.a, tt.b), "Compare(%v, %v)", tt.a, tt.b)
	}
}

func TestStory(t *testing.T) {
	first := Clock(nil).Tick("ada") // Ada writes a page and sends it to Bob
	bob := Clock(nil).Receive("bob", first)
	assert.Equal(t, Clock{"ada": 1, "bob": 1}, bob)
	bobsEdit := bob.Tick("bob")
	adasEdit := first.Tick("ada") // meanwhile Ada goes on writing
	assert.Equal(t, Before, Compare(first, bobsEdit), "Bob knew Ada's first version")
	assert.Equal(t, Concurrent, Compare(adasEdit, bobsEdit), "neither knew about the other: a conflict")
	merged := adasEdit.Receive("ada", bobsEdit) // Ada solves it
	assert.Equal(t, After, Compare(merged, bobsEdit))
	assert.Equal(t, After, Compare(merged, adasEdit))
}
