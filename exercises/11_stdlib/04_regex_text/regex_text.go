// regex_text: Text surgery
//
// Reach for the strings package first: it is fast and easy to read. Use regexp
// for real patterns.
//
// YOUR TASK: write both functions.
//
// Check it:  go run . check regex_text
// Stuck?     go run . hint regex_text

package regextext

// ParseEnv reads lines like "KEY=value". Spaces around key and value don't
// count. Empty lines, comments (#...) and lines without = are skipped. Values
// may contain = themselves.
func ParseEnv(text string) map[string]string {
	// TODO
	return nil
}

// HideEmails replaces the part before the @ of every address with ***, so logs
// don't leak personal data.
func HideEmails(s string) string {
	// TODO
	return s
}
