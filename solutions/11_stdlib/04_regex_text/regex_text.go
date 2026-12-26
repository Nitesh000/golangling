// regex_text: Text surgery (one possible solution)

package regextext

import (
	"regexp"
	"strings"
)

var emailRE = regexp.MustCompile(`[\w.+-]+@([\w-]+\.[\w.-]*\w)`)

// ParseEnv reads lines like "KEY=value". Spaces around key and value don't
// count. Empty lines, comments (#...) and lines without = are skipped. Values
// may contain = themselves.
func ParseEnv(text string) map[string]string {
	env := map[string]string{}
	for line := range strings.Lines(text) {
		line = strings.TrimSpace(line)
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		if key, value, ok := strings.Cut(line, "="); ok {
			env[strings.TrimSpace(key)] = strings.TrimSpace(value)
		}
	}
	return env
}

// HideEmails replaces the part before the @ of every address with ***, so logs
// don't leak personal data.
func HideEmails(s string) string {
	return emailRE.ReplaceAllString(s, "***@$1")
}
