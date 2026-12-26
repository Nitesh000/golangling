package sagas

import (
	"context"
	"errors"
	"testing"

	"github.com/stretchr/testify/assert"
)

type trip struct {
	log  []string
	fail map[string]error // "do car" or "undo hotel"
}

func (tr *trip) act(what string) func(context.Context) error {
	return func(ctx context.Context) error {
		if ctx.Err() != nil {
			return ctx.Err()
		}
		tr.log = append(tr.log, what)
		return tr.fail[what]
	}
}

func (tr *trip) steps() (out []Step) {
	for _, n := range []string{"flight", "hotel", "car"} {
		out = append(out, Step{n, tr.act("do " + n), tr.act("undo " + n)})
	}
	return out
}

func TestSuccess(t *testing.T) {
	tr := &trip{}
	assert.NoError(t, Run(t.Context(), tr.steps()))
	assert.Equal(t, []string{"do flight", "do hotel", "do car"}, tr.log)
}

func TestUndo(t *testing.T) {
	sold := errors.New("no cars left")
	tr := &trip{fail: map[string]error{"do car": sold}}
	err := Run(t.Context(), tr.steps())
	assert.ErrorIs(t, err, sold)
	assert.ErrorContains(t, err, "car")
	assert.Equal(t, []string{"do flight", "do hotel", "do car", "undo hotel", "undo flight"}, tr.log)
}

func TestUndoFails(t *testing.T) {
	sold, down := errors.New("no cars left"), errors.New("hotel service is down")
	tr := &trip{fail: map[string]error{"do car": sold, "undo hotel": down}}
	err := Run(t.Context(), tr.steps())
	assert.ErrorIs(t, err, sold)
	assert.ErrorIs(t, err, down, "somebody has to repair this by hand, so it must be in the error")
	assert.ErrorContains(t, err, "hotel")
	assert.Equal(t, []string{"undo hotel", "undo hotel", "undo hotel", "undo flight"}, tr.log[3:], "three attempts, and then the flight anyway")
}

func TestCancelled(t *testing.T) {
	tr := &trip{}
	ctx, cancel := context.WithCancel(t.Context())
	steps := tr.steps()
	steps[1].Do = func(context.Context) error { tr.log = append(tr.log, "do hotel"); cancel(); return nil }
	assert.ErrorIs(t, Run(ctx, steps), context.Canceled)
	assert.Equal(t, []string{"do flight", "do hotel", "undo hotel", "undo flight"}, tr.log, "the customer has left, the bookings must go too")
}

func TestNothingToUndo(t *testing.T) {
	boom := errors.New("boom")
	assert.ErrorIs(t, Run(t.Context(), []Step{{Name: "look", Do: func(context.Context) error { return nil }},
		{Name: "leap", Do: func(context.Context) error { return boom }}}), boom)
}
