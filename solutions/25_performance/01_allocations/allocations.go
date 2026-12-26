// allocations: Bug hunt: the slow report (one possible solution)

package allocations

import (
	"strconv"
	"strings"
)

// Report returns lines like "0: 42", one per value.
func Report(values []int) string {
	var sb strings.Builder
	sb.Grow(len(values) * 16) // a good guess saves growing again and again
	var buf [20]byte
	for i, v := range values {
		sb.Write(strconv.AppendInt(buf[:0], int64(i), 10))
		sb.WriteString(": ")
		sb.Write(strconv.AppendInt(buf[:0], int64(v), 10))
		sb.WriteByte('\n')
	}
	return sb.String()
}
