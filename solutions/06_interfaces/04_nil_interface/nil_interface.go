// nil_interface: Bug hunt: nil that isn't nil (one possible solution)

package nilinterface

type Logger interface {
	Log(msg string)
}

type ConsoleLogger struct{ Lines []string }

func (c *ConsoleLogger) Log(msg string) { c.Lines = append(c.Lines, msg) }

// NewLogger returns a logger, or nil when enabled is false.
func NewLogger(enabled bool) Logger {
	if !enabled {
		return nil // an untyped nil: no type, no value
	}
	return &ConsoleLogger{}
}

// Run does some work and logs it if there is a logger.
func Run(l Logger) string {
	if l != nil {
		l.Log("working")
	}
	return "done"
}
