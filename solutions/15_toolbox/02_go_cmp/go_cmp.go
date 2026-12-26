// go_cmp: go-cmp: show me the difference (one possible solution)

package gocmp

import (
	"time"

	"github.com/google/go-cmp/cmp"
	"github.com/google/go-cmp/cmp/cmpopts"
)

type Item struct {
	Name string
	Qty  int
}

type Order struct {
	ID      string
	Created time.Time
	Items   []Item
	Tags    []string
}

func DiffOrders(want, got Order) string {
	return cmp.Diff(want, got,
		cmpopts.IgnoreFields(Order{}, "ID", "Created"),
		cmpopts.SortSlices(func(a, b string) bool { return a < b }),
		cmpopts.EquateEmpty(),
	)
}
