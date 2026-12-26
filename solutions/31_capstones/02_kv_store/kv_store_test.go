package kvstore

import (
	"fmt"
	"os"
	"path/filepath"
	"sync"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func open(t *testing.T, path string) *Store {
	t.Helper()
	s, err := Open(path)
	require.NoError(t, err)
	t.Cleanup(func() { s.Close() })
	return s
}

func want(t *testing.T, s *Store, key, value string) {
	t.Helper()
	got, ok := s.Get(key)
	assert.True(t, ok, "key %q is missing", key)
	assert.Equal(t, value, got, "value of %q", key)
}

func TestSurvivesRestart(t *testing.T) {
	path := filepath.Join(t.TempDir(), "db")
	s := open(t, path)
	require.NoError(t, s.Set("name", "ada"))
	require.NoError(t, s.Set("name", "grace"))
	require.NoError(t, s.Set("strange\nkey", "two\nlines \"quoted\" ü"))
	require.NoError(t, s.Set("empty", ""))
	require.NoError(t, s.Set("temp", "x"))
	require.NoError(t, s.Del("temp"))
	require.NoError(t, s.Del("never existed"))
	want(t, s, "name", "grace")
	require.NoError(t, s.Close())

	s = open(t, path)
	want(t, s, "name", "grace")
	want(t, s, "strange\nkey", "two\nlines \"quoted\" ü")
	want(t, s, "empty", "")
	_, ok := s.Get("temp")
	assert.False(t, ok, "a deleted key came back")
}

func TestSurvivesCrashWhileWriting(t *testing.T) {
	path := filepath.Join(t.TempDir(), "db")
	s := open(t, path)
	require.NoError(t, s.Set("a", "1"))
	require.NoError(t, s.Set("b", "a longer value that gets cut off"))
	require.NoError(t, s.Close())
	info, err := os.Stat(path)
	require.NoError(t, err, "where is the log? It should be at the path given to Open")
	require.NoError(t, os.Truncate(path, info.Size()-10))

	s = open(t, path)
	want(t, s, "a", "1")
	_, ok := s.Get("b")
	assert.False(t, ok, "half a record must not count")
	require.NoError(t, s.Set("c", "3"))
	require.NoError(t, s.Close())
	s = open(t, path)
	want(t, s, "a", "1")
	want(t, s, "c", "3") // lost if the garbage wasn't cut off
}

func TestCompact(t *testing.T) {
	path := filepath.Join(t.TempDir(), "db")
	s := open(t, path)
	for i := range 200 {
		require.NoError(t, s.Set("counter", fmt.Sprint(i)))
	}
	before, err := os.Stat(path)
	require.NoError(t, err)
	require.NoError(t, s.Compact())
	after, err := os.Stat(path)
	require.NoError(t, err)
	assert.Less(t, after.Size(), before.Size()/50, "size of the log after compacting")
	require.NoError(t, s.Set("later", "x"))
	require.NoError(t, s.Close())
	s = open(t, path)
	want(t, s, "counter", "199")
	want(t, s, "later", "x")
}

func TestConcurrent(t *testing.T) {
	path := filepath.Join(t.TempDir(), "db")
	s := open(t, path)
	var wg sync.WaitGroup
	for i := range 20 {
		wg.Go(func() {
			assert.NoError(t, s.Set(fmt.Sprint(i), "v"))
			s.Get(fmt.Sprint(i))
		})
	}
	wg.Go(func() { assert.NoError(t, s.Compact()) })
	wg.Wait()
	require.NoError(t, s.Close())
	s = open(t, path)
	for i := range 20 {
		want(t, s, fmt.Sprint(i), "v")
	}
}
