package gocompat

import (
	"errors"
	"testing"

	"github.com/stretchr/testify/assert"
)

// --- code of your users, written for v1.4 ---

type oldLogger struct{ lines []string }

func (l *oldLogger) Log(msg string) { l.lines = append(l.lines, msg) }

var _ Logger = (*oldLogger)(nil)

var fetch func(string) (string, error) = Fetch

// --- code for v1.5 ---

type newLogger struct {
	oldLogger
	retries int
}

func (l *newLogger) LogRetry(string) { l.retries++ }

func failing(t *testing.T, times int) (calls *int) {
	calls = new(int)
	old := Get
	t.Cleanup(func() { Get = old })
	Get = func(url string) (string, error) {
		*calls++
		if *calls <= times {
			return "", errors.New("timeout")
		}
		return "page " + url, nil
	}
	return calls
}

func TestOldCode(t *testing.T) {
	calls := failing(t, 1)
	_, err := fetch("a")
	assert.Error(t, err, "in v1.4 nothing was tried again, and that must stay so")
	assert.Equal(t, 1, *calls)
	body, err := fetch("a")
	assert.NoError(t, err)
	assert.Equal(t, "page a", body)
}

func TestNewCode(t *testing.T) {
	calls := failing(t, 2)
	l := &newLogger{}
	body, err := FetchWith("a", Retries(3), WithLogger(l))
	assert.NoError(t, err)
	assert.Equal(t, "page a", body)
	assert.Equal(t, 3, *calls)
	assert.Equal(t, 2, l.retries)
	assert.Empty(t, l.lines)
}

func TestOldLoggerWithNewCode(t *testing.T) {
	failing(t, 100)
	l := &oldLogger{}
	_, err := FetchWith("a", Retries(1), WithLogger(l))
	assert.Error(t, err)
	assert.Equal(t, []string{"failed: a"}, l.lines)
	_, err = FetchWith("a")
	assert.Error(t, err, "no logger, no crash")
}
