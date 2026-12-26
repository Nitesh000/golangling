// fuzzing: Let the computer find the bug
//
// Run-length encoding squeezes "aaab" into "3a1b". It works on every example
// its author thought of. A fuzz test tries inputs nobody thought of.
//
// Run the fuzzer yourself once you pass, it is fun to watch:
//
//	go test -fuzz=FuzzRoundTrip -fuzztime=10s ./exercises/10_testing/05_fuzzing
//
// YOUR TASK: make Decode(Encode(s)) == s true for every string. You may change
// the encoded format as you like.
//
// Check it:  go run . check fuzzing
// Stuck?     go run . hint fuzzing

package fuzzing

import (
	"strconv"
	"strings"
)

func Encode(s string) string {
	var sb strings.Builder
	for i := 0; i < len(s); {
		j := i
		for j < len(s) && s[j] == s[i] {
			j++
		}
		sb.WriteString(strconv.Itoa(j-i) + string(s[i]))
		i = j
	}
	return sb.String()
}

func Decode(s string) string {
	var sb strings.Builder
	count := 0
	for _, r := range s {
		if r >= '0' && r <= '9' {
			count = count*10 + int(r-'0')
			continue
		}
		sb.WriteString(strings.Repeat(string(r), count))
		count = 0
	}
	return sb.String()
}
