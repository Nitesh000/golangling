package explain

import (
	"strings"
	"testing"
)

func TestCompile(t *testing.T) {
	tests := map[string]string{
		"declared and not used: total":                           "`total`",
		`"os" imported and not used`:                             "`os`",
		"undefined: strings":                                     "without importing",
		"undefined: strings.toUpper":                             "Capital",
		"undefined: answer":                                      "doesn't know the name `answer`",
		"no new variables on left side of :=":                    "already exists",
		"assignment mismatch: 1 variable but f returns 2 values": "gives back 2 value(s), but you are catching 1",
		"missing return":                                         "closing brace",
		`cannot use "x" (untyped string constant) as int value in assignment`:          "needs a `int`",
		"invalid operation: a + b (mismatched types int and float64)":                  "`int` and `float64`",
		"syntax error: unexpected newline in composite literal; possibly missing ',' ": "",
	}
	for msg, want := range tests {
		tip, ok := Compile(msg)
		if !ok {
			t.Errorf("no explanation for %q", msg)
			continue
		}
		if !strings.Contains(tip.Why, want) {
			t.Errorf("%q explained as %q, want it to mention %q", msg, tip.Why, want)
		}
		if strings.Contains(tip.Why+tip.Fix, "$") {
			t.Errorf("%q left a placeholder: %q / %q", msg, tip.Why, tip.Fix)
		}
	}
	if _, ok := Compile("something nobody has seen"); ok {
		t.Error("unknown messages must not get a made-up explanation")
	}
}

func TestRuntime(t *testing.T) {
	for _, out := range []string{
		"panic: assignment to entry in nil map",
		"panic: runtime error: index out of range [3] with length 3",
		"fatal error: all goroutines are asleep - deadlock!",
		"WARNING: DATA RACE\nRead at",
		"panic: test timed out after 10s",
	} {
		if _, ok := Runtime(out); !ok {
			t.Errorf("no explanation for %q", out)
		}
	}
}
