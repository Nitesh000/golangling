package eventbus

import (
	"context"
	"errors"
	"testing"

	"github.com/stretchr/testify/assert"
)

type OrderPlaced struct {
	ID    int
	Email string
}

type OrderPaid struct{ ID int }

func TestBus(t *testing.T) {
	var b Bus
	var log []string
	mailDown, stockDown := errors.New("mail server down"), errors.New("stock unknown")
	var mailErr, stockErr error
	Subscribe(&b, func(_ context.Context, e OrderPlaced) error { log = append(log, "mail to "+e.Email); return mailErr })
	Subscribe(&b, func(_ context.Context, e OrderPlaced) error { log = append(log, "stock"); return stockErr })
	Subscribe(&b, func(_ context.Context, e OrderPaid) error { log = append(log, "ship"); return nil })

	assert.NoError(t, b.Publish(t.Context(), OrderPlaced{1, "ada@example.com"}))
	assert.Equal(t, []string{"mail to ada@example.com", "stock"}, log)
	log = nil
	assert.NoError(t, b.Publish(t.Context(), OrderPaid{1}))
	assert.Equal(t, []string{"ship"}, log)

	log, mailErr, stockErr = nil, mailDown, stockDown
	err := b.Publish(t.Context(), OrderPlaced{2, "bob@example.com"})
	assert.ErrorIs(t, err, mailDown)
	assert.ErrorIs(t, err, stockDown)
	assert.Len(t, log, 2, "a broken mail server must not stop the stock")
}

func TestNobodyListens(t *testing.T) {
	var b Bus
	assert.NoError(t, b.Publish(t.Context(), "just a string"))
}

func TestContext(t *testing.T) {
	type key struct{}
	var b Bus
	called := false
	Subscribe(&b, func(ctx context.Context, _ int) error { called = ctx.Value(key{}) == "trace-1"; return nil })
	b.Publish(context.WithValue(t.Context(), key{}, "trace-1"), 42)
	assert.True(t, called, "the handler needs the context of the publisher")
}
