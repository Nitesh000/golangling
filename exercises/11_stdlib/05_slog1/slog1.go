// slog1: Logs that machines can read
//
// In production nobody reads logs line by line; they are searched. So write
// data, not sentences:
//
//	slog.Info("order paid", "id", 7, "cents", 1250)
//	{"level":"INFO","msg":"order paid","id":7,"cents":1250}
//
// YOUR TASK: complete both functions.
//
// Check it:  go run . check slog1
// Stuck?     go run . hint slog1

package slog1

import (
	"io"
	"log/slog"
)

// NewLogger writes JSON to w and drops messages below level. Every line has
// the attribute "service". The value of an attribute called "password" is
// replaced by "[hidden]", whoever logs it.
func NewLogger(w io.Writer, level slog.Level, service string) *slog.Logger {
	// TODO
	return slog.New(slog.DiscardHandler)
}

// LogPayment logs a payment of 0 or more cents as info with the message
// "payment", and a negative one as a warning with the message "refund". Both
// carry the attributes "id" and "cents".
func LogPayment(l *slog.Logger, id, cents int) {
	// TODO
}
