// zap1: zap: logging at full speed
//
// slog is built in, but countless services use Uber's zap because it is
// extremely fast.
//
// YOUR TASK: write both functions.
//
// Check it:  go run . check zap1
// Stuck?     go run . hint zap1

package zap1

import (
	"io"

	"go.uber.org/zap"
	"go.uber.org/zap/zapcore"
)

// New returns a logger that writes JSON lines to w, starting at level.
func New(w io.Writer, level zapcore.Level) *zap.Logger {
	// TODO
	return zap.NewNop()
}

// Pay calls charge and logs what happens. All lines carry order_id and cents.
//
//	debug  "charging"        before the call
//	info   "paid"            on success
//	error  "payment failed"  on failure, with the field "error"
func Pay(log *zap.Logger, orderID string, cents int, charge func() error) error {
	// TODO
	return charge()
}
