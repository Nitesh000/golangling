// zap1: zap: logging at full speed (one possible solution)

package zap1

import (
	"io"

	"go.uber.org/zap"
	"go.uber.org/zap/zapcore"
)

// New returns a logger that writes JSON lines to w, starting at level.
func New(w io.Writer, level zapcore.Level) *zap.Logger {
	enc := zapcore.NewJSONEncoder(zap.NewProductionEncoderConfig())
	return zap.New(zapcore.NewCore(enc, zapcore.AddSync(w), level))
}

// Pay calls charge and logs what happens. All lines carry order_id and cents.
//
//	debug  "charging"        before the call
//	info   "paid"            on success
//	error  "payment failed"  on failure, with the field "error"
func Pay(log *zap.Logger, orderID string, cents int, charge func() error) error {
	log = log.With(zap.String("order_id", orderID), zap.Int("cents", cents))
	log.Debug("charging")
	if err := charge(); err != nil {
		log.Error("payment failed", zap.Error(err))
		return err
	}
	log.Info("paid")
	return nil
}
