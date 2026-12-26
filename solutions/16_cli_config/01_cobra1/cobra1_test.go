package cobra1

import (
	"bytes"
	"strings"
	"testing"
)

func run(args string) (string, error) {
	var out bytes.Buffer
	root := NewRoot()
	root.SetOut(&out)
	root.SetErr(&bytes.Buffer{})
	root.SetArgs(strings.Fields(args))
	err := root.Execute()
	return out.String(), err
}

func TestCommands(t *testing.T) {
	for args, want := range map[string]string{
		"greet Ada":         "Hello, Ada!\n",
		"greet Ada --shout": "HELLO, ADA!\n",
		"greet -s -t 2 Bob": "HELLO, BOB!\nHELLO, BOB!\n",
		"add 1 2 3":         "6\n",
	} {
		if got, err := run(args); got != want || err != nil {
			t.Errorf("tool %s\n got %q, error %v\nwant %q", args, got, err, want)
		}
	}
}

func TestMistakes(t *testing.T) {
	for _, args := range []string{"greet", "greet a b", "add", "add 1 x", "fly"} {
		if _, err := run(args); err == nil {
			t.Errorf("tool %s: want an error", args)
		}
	}
}
