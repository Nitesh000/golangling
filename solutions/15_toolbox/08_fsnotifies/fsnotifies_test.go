package fsnotifies

import (
	"context"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func save(t *testing.T, dir, name string) {
	t.Helper()
	require.NoError(t, os.WriteFile(filepath.Join(dir, name), []byte("package x\n"), 0o644))
}

func TestWatch(t *testing.T) {
	dir := t.TempDir()
	w, err := New(dir, ".go")
	require.NoError(t, err)

	ctx, cancel := context.WithCancel(t.Context())
	reports := make(chan []string, 100)
	done := make(chan error, 1)
	go func() { done <- w.Run(ctx, func(names []string) { reports <- names }) }()

	next := func() []string {
		t.Helper()
		select {
		case names := <-reports:
			return names
		case <-time.After(5 * time.Second):
			t.Fatal("a file changed, but nothing was reported within 5 seconds")
			return nil
		}
	}

	for range 10 {
		save(t, dir, "b.go")
	}
	save(t, dir, "notes.txt")
	save(t, dir, "a.go")
	assert.Equal(t, []string{"a.go", "b.go"}, next(), "many quick changes are one report, without notes.txt")

	time.Sleep(3 * quiet)
	assert.Empty(t, reports, "nothing changed, so there is nothing to report")

	save(t, dir, "b.go")
	assert.Equal(t, []string{"b.go"}, next(), "the second report contains only what is new")

	cancel()
	select {
	case err := <-done:
		assert.NoError(t, err)
	case <-time.After(5 * time.Second):
		t.Fatal("Run didn't stop when ctx was cancelled")
	}
}

func TestMissingFolder(t *testing.T) {
	_, err := New(filepath.Join(t.TempDir(), "nope"), ".go")
	assert.Error(t, err)
}
