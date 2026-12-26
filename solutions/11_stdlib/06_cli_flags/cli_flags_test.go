package cliflags

import (
	"bytes"
	"strings"
	"testing"
)

const input = "Go is fun\nrust too\nlet's GO\n"

func TestRun(t *testing.T) {
	tests := []struct {
		args string
		out  string
		code int
	}{
		{"Go", "Go is fun\n", 0},
		{"-i go", "Go is fun\nlet's GO\n", 0},
		{"-n -i go", "1:Go is fun\n3:let's GO\n", 0},
		{"-c -i go", "2\n", 0},
		{"java", "", 1},
		{"-c java", "0\n", 1},
	}
	for _, tt := range tests {
		t.Run(tt.args, func(t *testing.T) {
			var out, errOut bytes.Buffer
			code := Run(strings.Fields(tt.args), strings.NewReader(input), &out, &errOut)
			if out.String() != tt.out || code != tt.code {
				t.Errorf("printed %q with exit code %d, want %q with %d", out.String(), code, tt.out, tt.code)
			}
		})
	}
}

func TestUsage(t *testing.T) {
	for _, args := range [][]string{{}, {"a", "b"}, {"-x", "a"}} {
		var out, errOut bytes.Buffer
		if code := Run(args, strings.NewReader(input), &out, &errOut); code != 2 || errOut.Len() == 0 {
			t.Errorf("args %q: exit code %d with %q on stderr, want 2 and a message", args, code, errOut.String())
		}
	}
}
