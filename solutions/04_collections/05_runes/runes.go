// runes: Text is trickier than it looks (one possible solution)

package runes

import (
	"strings"
	"unicode"
	"unicode/utf8"
)

// Length returns the number of characters, not bytes.
func Length(s string) int {
	return utf8.RuneCountInString(s)
}

// Reverse returns the characters of s in opposite order.
func Reverse(s string) string {
	r := []rune(s)
	for i, j := 0, len(r)-1; i < j; i, j = i+1, j-1 {
		r[i], r[j] = r[j], r[i]
	}
	return string(r)
}

// Initials turns "ada lovelace" into "AL".
func Initials(name string) string {
	out := ""
	for _, word := range strings.Fields(name) {
		first, _ := utf8.DecodeRuneInString(word)
		out += string(unicode.ToUpper(first))
	}
	return out
}
