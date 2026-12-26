// runes: Text is trickier than it looks
//
// Strings are stored as UTF-8 bytes, and one character may need several:
//
//	len("héllo")          // 6 bytes!
//	[]rune("héllo")       // 5 characters
//	for i, r := range s   // r is a whole character
//
// YOUR TASK: write three functions that work in every language.
//
// Check it:  go run . check runes
// Stuck?     go run . hint runes

package runes

// Length returns the number of characters, not bytes.
func Length(s string) int {
	return len(s)
}

// Reverse returns the characters of s in opposite order.
func Reverse(s string) string {
	// TODO
	return s
}

// Initials turns "ada lovelace" into "AL".
func Initials(name string) string {
	// TODO
	return ""
}
