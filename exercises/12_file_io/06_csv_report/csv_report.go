// csv_report: Spreadsheets in and out
//
// Sooner or later somebody sends you a spreadsheet. CSV looks simple until a
// name contains a comma, so leave the details to encoding/csv.
//
// Both functions work with io.Reader and io.Writer instead of file names. That
// way they handle files, web requests and test strings alike.
//
// YOUR TASK: add up what each customer spent, and write the result as CSV.
//
// Check it:  go run . check csv_report
// Stuck?     go run . hint csv_report

package csvreport

import "io"

// ReadTotals reads rows of customer,product,amount after a header line, and
// returns the sum per customer. If an amount isn't a whole number, the error
// mentions the line, as in "line 3: ...".
func ReadTotals(r io.Reader) (map[string]int, error) {
	// TODO
	return nil, nil
}

// WriteTotals writes the header customer,total and then one row per customer,
// sorted by name.
func WriteTotals(w io.Writer, totals map[string]int) error {
	// TODO
	return nil
}
