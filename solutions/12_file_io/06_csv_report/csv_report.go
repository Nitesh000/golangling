// csv_report: Spreadsheets in and out (one possible solution)

package csvreport

import (
	"encoding/csv"
	"errors"
	"fmt"
	"io"
	"maps"
	"slices"
	"strconv"
)

// ReadTotals reads rows of customer,product,amount after a header line, and
// returns the sum per customer. If an amount isn't a whole number, the error
// mentions the line, as in "line 3: ...".
func ReadTotals(r io.Reader) (map[string]int, error) {
	cr := csv.NewReader(r)
	cr.FieldsPerRecord = 3
	if _, err := cr.Read(); err != nil {
		return nil, fmt.Errorf("header: %w", err)
	}
	totals := map[string]int{}
	for {
		row, err := cr.Read()
		if errors.Is(err, io.EOF) {
			return totals, nil
		}
		if err != nil {
			return nil, err // csv errors mention the line already
		}
		amount, err := strconv.Atoi(row[2])
		if err != nil {
			line, _ := cr.FieldPos(2)
			return nil, fmt.Errorf("line %d: %w", line, err)
		}
		totals[row[0]] += amount
	}
}

// WriteTotals writes the header customer,total and then one row per customer,
// sorted by name.
func WriteTotals(w io.Writer, totals map[string]int) error {
	cw := csv.NewWriter(w)
	cw.Write([]string{"customer", "total"}) // errors show up in cw.Error below
	for _, name := range slices.Sorted(maps.Keys(totals)) {
		cw.Write([]string{name, strconv.Itoa(totals[name])})
	}
	cw.Flush()
	return cw.Error()
}
