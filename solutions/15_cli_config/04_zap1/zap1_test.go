package zap1

import (
	"bytes"
	"encoding/json"
	"errors"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"go.uber.org/zap"
	"go.uber.org/zap/zapcore"
	"go.uber.org/zap/zaptest/observer"
)

func TestNew(t *testing.T) {
	var buf bytes.Buffer
	log := New(&buf, zapcore.InfoLevel)
	log.Debug("hidden")
	log.Info("shown", zap.Int("n", 7))
	log.Sync()
	var line map[string]any
	require.NoError(t, json.Unmarshal(buf.Bytes(), &line), "want exactly one JSON line, got %q", buf.String())
	assert.Equal(t, "shown", line["msg"])
	assert.Equal(t, "info", line["level"])
	assert.EqualValues(t, 7, line["n"])
}

func TestPay(t *testing.T) {
	core, logs := observer.New(zapcore.DebugLevel)
	require.NoError(t, Pay(zap.New(core), "A1", 500, func() error { return nil }))
	declined := errors.New("card declined")
	require.ErrorIs(t, Pay(zap.New(core), "A2", 900, func() error { return declined }), declined)

	var got []string
	for _, e := range logs.All() {
		got = append(got, e.Level.String()+" "+e.Message)
		assert.Contains(t, e.ContextMap(), "order_id")
		assert.Contains(t, e.ContextMap(), "cents")
	}
	assert.Equal(t, []string{"debug charging", "info paid", "debug charging", "error payment failed"}, got)
	assert.Equal(t, "card declined", logs.All()[logs.Len()-1].ContextMap()["error"])
}
