package nilinterface

import "testing"

func TestDisabled(t *testing.T) {
	l := NewLogger(false)
	if l != nil {
		t.Errorf("NewLogger(false) != nil, although it holds a nil %T", l)
	}
	if got := Run(l); got != "done" {
		t.Errorf("Run = %q, want %q", got, "done")
	}
}

func TestEnabled(t *testing.T) {
	l := NewLogger(true)
	Run(l)
	c, ok := l.(*ConsoleLogger)
	if !ok || c == nil || len(c.Lines) != 1 {
		t.Errorf("NewLogger(true) should give a working *ConsoleLogger, got %#v", l)
	}
}
