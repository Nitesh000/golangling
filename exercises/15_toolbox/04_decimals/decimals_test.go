package decimals

import (
	"slices"
	"testing"
)

func TestInvoice(t *testing.T) {
	for _, tt := range []struct {
		price string
		qty   int
		tax   string
		want  string
	}{
		{"19.99", 3, "0", "59.97"},
		{"1.10", 3, "5", "3.47"},
		{"1.005", 1, "0", "1.01"},
		{"0.35", 7, "10", "2.70"},
	} {
		if got, err := Invoice(tt.price, tt.qty, tt.tax); got != tt.want || err != nil {
			t.Errorf("Invoice(%s, %d, %s%%) = %s, %v, want %s", tt.price, tt.qty, tt.tax, got, err, tt.want)
		}
	}
	if _, err := Invoice("free", 1, "0"); err == nil {
		t.Error(`the price "free" was accepted`)
	}
}

func TestSplit(t *testing.T) {
	for _, tt := range []struct {
		amount string
		n      int
		want   []string
	}{
		{"10.00", 3, []string{"3.34", "3.33", "3.33"}},
		{"0.05", 3, []string{"0.02", "0.02", "0.01"}},
		{"9.00", 2, []string{"4.50", "4.50"}},
	} {
		if got, err := Split(tt.amount, tt.n); !slices.Equal(got, tt.want) || err != nil {
			t.Errorf("Split(%s, %d) = %v, %v, want %v", tt.amount, tt.n, got, err, tt.want)
		}
	}
}
