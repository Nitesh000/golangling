// fuzzing: Let the computer find the bug (one possible solution)

package fuzzing

import (
	"bytes"
	"strconv"
)

// Encode writes each run as count, colon, byte. The colon keeps digits in the
// text apart from the count, and working on bytes keeps any input intact.
func Encode(s string) string {
	var out []byte
	for i := 0; i < len(s); {
		j := i
		for j < len(s) && s[j] == s[i] {
			j++
		}
		out = strconv.AppendInt(out, int64(j-i), 10)
		out = append(out, ':', s[i])
		i = j
	}
	return string(out)
}

func Decode(s string) string {
	var out []byte
	for len(s) > 0 {
		colon := bytes.IndexByte([]byte(s), ':')
		if colon < 1 || colon+1 >= len(s) {
			break // not something Encode wrote
		}
		count, err := strconv.Atoi(s[:colon])
		if err != nil {
			break
		}
		out = append(out, bytes.Repeat([]byte{s[colon+1]}, count)...)
		s = s[colon+2:]
	}
	return string(out)
}
