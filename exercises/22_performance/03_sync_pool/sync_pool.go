// sync_pool: Reuse, don't recreate
//
// A busy server creates the same kind of temporary buffer thousands of times
// per second. sync.Pool lets goroutines share them.
//
// YOUR TASK: make Render reuse its buffer. The result must belong to the
// caller: it may never change after it was returned. The goal is less than
// 2 KB per call; now it's about 60 KB.
//
// Check it:  go run . check sync_pool
// Stuck?     go run . hint sync_pool

package syncpool

import (
	"bytes"
	"fmt"
)

type Row struct {
	Name  string
	Score int
}

// Render draws a table and returns only its last line, the summary.
func Render(rows []Row) []byte {
	buf := new(bytes.Buffer)
	buf.Grow(60 << 10)
	return render(buf, rows)
}

// render is given; you don't need to change it.
func render(buf *bytes.Buffer, rows []Row) []byte {
	total := 0
	for _, r := range rows {
		buf.WriteString(r.Name)
		buf.WriteString("........................................\n")
		total += r.Score
	}
	start := buf.Len()
	fmt.Fprintf(buf, "%d rows, total %d, table size %d", len(rows), total, start)
	return buf.Bytes()[start:]
}
