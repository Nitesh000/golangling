// go_cmp: go-cmp: show me the difference
//
// For big structs "got {...} want {...}" is unreadable. go-cmp shows only the
// parts that differ, and lets you say what doesn't matter.
//
// YOUR TASK: write DiffOrders. It returns "" when two orders mean the same:
//
//   - ID and Created are generated and don't matter
//   - the order of the Tags doesn't matter
//   - nil and empty Tags are the same
//
// Check it:  go run . check go_cmp
// Stuck?     go run . hint go_cmp

package gocmp

import "time"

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
	// TODO
	return ""
}
