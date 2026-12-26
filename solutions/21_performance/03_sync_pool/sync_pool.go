// sync_pool: Reuse, don't recreate (one possible solution)

package syncpool

import (
	"bytes"
	"fmt"
	"sync"
)

type Row struct {
	Name  string
	Score int
}

var pool = sync.Pool{New: func() any {
	buf := new(bytes.Buffer)
	buf.Grow(60 << 10)
	return buf
}}

// Render draws a table and returns only its last line, the summary.
func Render(rows []Row) []byte {
	buf := pool.Get().(*bytes.Buffer)
	defer pool.Put(buf)
	buf.Reset()
	// The result points into buf, which goes back to the pool. Hand out a copy.
	return bytes.Clone(render(buf, rows))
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
