package csvreport

import (
	"errors"
	"maps"
	"strings"
	"testing"
)

const sales = `customer,product,amount
"Smith, Ada",shovel,30
Bob,"the ""big"" lamp",12
"Smith, Ada",carrots,5
`

func TestReadTotals(t *testing.T) {
	got, err := ReadTotals(strings.NewReader(sales))
	want := map[string]int{"Smith, Ada": 35, "Bob": 12}
	if err != nil || !maps.Equal(got, want) {
		t.Errorf("ReadTotals = %v, %v\nwant %v", got, err, want)
	}
}

func TestReadTotalsReportsTheLine(t *testing.T) {
	_, err := ReadTotals(strings.NewReader("customer,product,amount\nAda,lamp,3\nBob,lamp,three\n"))
	if err == nil || !strings.Contains(err.Error(), "line 3") {
		t.Errorf("the error is %v, but it should mention line 3", err)
	}
	if _, err := ReadTotals(strings.NewReader("customer,product,amount\nAda,lamp\n")); err == nil {
		t.Error("a row with a missing field returned no error")
	}
}

func TestWriteTotals(t *testing.T) {
	var sb strings.Builder
	err := WriteTotals(&sb, map[string]int{"Zoe": 1, "Smith, Ada": 35, "Bob": 12})
	if want := "customer,total\nBob,12\n\"Smith, Ada\",35\nZoe,1\n"; err != nil || sb.String() != want {
		t.Errorf("WriteTotals wrote %q, %v\nwant %q", sb.String(), err, want)
	}
}

var errDiskFull = errors.New("disk full")

type fullDisk struct{}

func (fullDisk) Write([]byte) (int, error) { return 0, errDiskFull }

func TestWriteTotalsReportsErrors(t *testing.T) {
	if err := WriteTotals(fullDisk{}, map[string]int{"Bob": 1}); !errors.Is(err, errDiskFull) {
		t.Errorf("writing to a full disk returned %v", err)
	}
}
