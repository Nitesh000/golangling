package tinycompiler

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestFold(t *testing.T) {
	for src, want := range map[string]string{
		"1 + 2":                  "3",
		"2 + 3*4":                "14",
		"(2 + 3) * 4":            "20",
		"60 * 60 * hours":        "3600 * hours",
		"hours * (60 * 60)":      "hours * 3600",
		"max(10-3, width/(4/2))": "max(7, width/2)",
		"a + b":                  "a + b",
		"7 / 2":                  "3",
		"5 - 8":                  "-3",
	} {
		got, err := Fold(src)
		assert.NoError(t, err)
		assert.Equal(t, want, got, "Fold(%q)", src)
	}
}

func TestDivisionByZero(t *testing.T) {
	assert.NotPanics(t, func() {
		got, err := Fold("1 / (2 - 2)")
		assert.NoError(t, err)
		assert.Equal(t, "1 / 0", got, "that is for the running program to complain about")
	})
}

func TestSyntaxError(t *testing.T) {
	_, err := Fold("1 + ")
	assert.Error(t, err)
}
