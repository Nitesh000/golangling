// slog1: Logs that machines can read (one possible solution)

package slog1

import (
	"io"
	"log/slog"
)

// NewLogger writes JSON to w and drops messages below level. Every line has
// the attribute "service". The value of an attribute called "password" is
// replaced by "[hidden]", whoever logs it.
func NewLogger(w io.Writer, level slog.Level, service string) *slog.Logger {
	h := slog.NewJSONHandler(w, &slog.HandlerOptions{
		Level: level,
		ReplaceAttr: func(_ []string, a slog.Attr) slog.Attr {
			if a.Key == "password" {
				return slog.String(a.Key, "[hidden]")
			}
			return a
		},
	})
	return slog.New(h).With("service", service)
}

// LogPayment logs a payment of 0 or more cents as info with the message
// "payment", and a negative one as a warning with the message "refund". Both
// carry the attributes "id" and "cents".
func LogPayment(l *slog.Logger, id, cents int) {
	if cents < 0 {
		l.Warn("refund", "id", id, "cents", cents)
		return
	}
	l.Info("payment", "id", id, "cents", cents)
}
