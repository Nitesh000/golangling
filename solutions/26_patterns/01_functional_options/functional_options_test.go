package options

import (
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestNew(t *testing.T) {
	s, err := New("localhost")
	require.NoError(t, err)
	assert.Equal(t, &Server{Host: "localhost", Port: 8080, Timeout: 30 * time.Second}, s, "defaults")

	s, err = New("x", WithPort(9000), WithTimeout(time.Second), WithTags("a"), WithTags("b", "c"))
	require.NoError(t, err)
	assert.Equal(t, &Server{Host: "x", Port: 9000, Timeout: time.Second, Tags: []string{"a", "b", "c"}}, s)
}

func TestInvalid(t *testing.T) {
	for name, opt := range map[string]Option{"port 0": WithPort(0), "port 70000": WithPort(70000), "timeout 0": WithTimeout(0)} {
		_, err := New("x", opt)
		assert.Error(t, err, name)
	}
}
