package ui

import (
	"os"
	"strings"
	"testing"
)

func TestReadmeShowsTheLogo(t *testing.T) {
	data, err := os.ReadFile("../../README.md")
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(strings.ReplaceAll(string(data), "\r\n", "\n"), Logo) {
		t.Error("README.md doesn't contain ui.Logo")
	}
}

// Centred lines of different lengths would shift against each other.
func TestLogoLinesAreEquallyLong(t *testing.T) {
	lines := strings.Split(Logo, "\n")
	for i, line := range lines {
		if len(line) != len(lines[0]) {
			t.Errorf("line %d has %d characters, line 1 has %d", i+1, len(line), len(lines[0]))
		}
	}
}
