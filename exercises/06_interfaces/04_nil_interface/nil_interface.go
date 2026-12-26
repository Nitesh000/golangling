// nil_interface: Bug hunt: nil that isn't nil
//
// This trap catches even experienced gophers. NewLogger should return nil when
// logging is off, and Run checks for nil. It crashes anyway.
//
// YOUR TASK: fix NewLogger. Leave Run and ConsoleLogger alone.
//
// Check it:  go run . check nil_interface
// Stuck?     go run . hint nil_interface

package nilinterface

type Logger interface {
	Log(msg string)
}

type ConsoleLogger struct{ Lines []string }

func (c *ConsoleLogger) Log(msg string) { c.Lines = append(c.Lines, msg) }

// NewLogger returns a logger, or nil when enabled is false.
func NewLogger(enabled bool) Logger {
	var l *ConsoleLogger
	if enabled {
		l = &ConsoleLogger{}
	}
	return l
}

// Run does some work and logs it if there is a logger.
func Run(l Logger) string {
	if l != nil {
		l.Log("working")
	}
	return "done"
}
