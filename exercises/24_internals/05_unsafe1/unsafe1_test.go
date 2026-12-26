package unsafe1

import (
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
)

var (
	sinkS string
	sinkB []byte
)

func TestResults(t *testing.T) {
	assert.Equal(t, "gopher", String([]byte("gopher")))
	assert.Equal(t, []byte("gopher"), Bytes("gopher"))
	assert.Len(t, FloatBytes([]float64{1, 2}), 16)
	assert.Empty(t, String(nil))
	assert.Empty(t, Bytes(""))
	assert.Empty(t, FloatBytes(nil))
}

func TestSameMemory(t *testing.T) {
	f := []float64{1, 2}
	b := FloatBytes(f)
	f[0] = 0
	assert.Equal(t, make([]byte, 8), b[:8], "b should show the change in f")
}

func TestNoAllocations(t *testing.T) {
	b, s, f := make([]byte, 5000), strings.Repeat("x", 5000), make([]float64, 5000)
	for name, fn := range map[string]func(){
		"String": func() { sinkS = String(b) }, "Bytes": func() { sinkB = Bytes(s) }, "FloatBytes": func() { sinkB = FloatBytes(f) },
	} {
		assert.Zero(t, testing.AllocsPerRun(20, fn), "%s copies", name)
	}
}
