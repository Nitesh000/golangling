package canceltree

import (
	"context"
	"errors"
	"io"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func wait(t *testing.T, ctx context.Context) {
	t.Helper()
	select {
	case <-ctx.Done():
	case <-time.After(2 * time.Second):
		t.Fatal("the context was not cancelled")
	}
}

func TestWatch(t *testing.T) {
	parent, cancelParent := context.WithCancel(t.Context())
	defer cancelParent()
	shutdown := make(chan struct{})
	ctx, stop := Watch(parent, shutdown)
	defer stop()
	child, cancelChild := context.WithTimeout(ctx, time.Hour)
	defer cancelChild()
	require.NoError(t, ctx.Err())
	close(shutdown)
	wait(t, child)
	assert.ErrorIs(t, context.Cause(child), ErrShutdown, "the cause must reach the children")
	assert.NoError(t, parent.Err(), "cancellation never goes up")

	other, stopOther := Watch(parent, make(chan struct{}))
	stopOther()
	wait(t, other)
	assert.NotErrorIs(t, context.Cause(other), ErrShutdown, "stop isn't a shutdown")
}

type key struct{}

func TestProcess(t *testing.T) {
	ctx, cancel := context.WithCancelCause(context.WithValue(t.Context(), key{}, "ada"))
	audited := false
	audit := func(ctx context.Context) error {
		audited = true
		assert.NoError(t, ctx.Err(), "the audit must not be cancelled")
		assert.Equal(t, "ada", ctx.Value(key{}), "the audit needs the values")
		_, limited := ctx.Deadline()
		assert.True(t, limited, "the audit needs its own timeout")
		return nil
	}
	assert.NoError(t, Process(ctx, func(context.Context) error { return nil }, audit))
	assert.True(t, audited)

	full := errors.New("disk full")
	audited = false
	assert.ErrorIs(t, Process(ctx, func(context.Context) error { return full }, audit), full)
	assert.True(t, audited, "failures belong in the audit too")

	left := errors.New("customer has left")
	err := Process(ctx, func(ctx context.Context) error { cancel(left); return ctx.Err() }, audit)
	assert.ErrorIs(t, err, left)
}

func TestCloseOnDone(t *testing.T) {
	r, _ := io.Pipe()
	ctx, cancel := context.WithCancel(t.Context())
	defer CloseOnDone(ctx, r)()
	time.AfterFunc(20*time.Millisecond, cancel)
	got := make(chan error, 1)
	go func() { _, err := r.Read(make([]byte, 1)); got <- err }()
	select {
	case err := <-got:
		assert.Error(t, err)
	case <-time.After(2 * time.Second):
		t.Fatal("Read still waits, although ctx is done")
	}

	r2, w2 := io.Pipe()
	ctx2, cancel2 := context.WithCancel(t.Context())
	stop := CloseOnDone(ctx2, r2)
	stop()
	cancel2()
	go w2.Write([]byte("x"))
	_, err := r2.Read(make([]byte, 1))
	assert.NoError(t, err, "after stop the reader stays open")
}
