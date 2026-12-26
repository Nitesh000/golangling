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
