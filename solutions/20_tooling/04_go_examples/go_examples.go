package goexamples

import (
	"strings"
	"unicode"
)

// Slug turns a title into the last part of a web address.
func Slug(title string) string {
	var b strings.Builder
	gap := false
	for _, r := range strings.ToLower(title) {
		if unicode.IsLetter(r) || unicode.IsDigit(r) {
			b.WriteRune(r)
			gap = false
			continue
		}
		if !gap {
			b.WriteByte('-')
		}
		gap = true
	}
	return strings.Trim(b.String(), "-")
}
