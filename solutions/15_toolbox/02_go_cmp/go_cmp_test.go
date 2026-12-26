package gocmp

import (
	"strings"
	"testing"
	"time"
)

func TestSame(t *testing.T) {
	a := Order{ID: "1", Created: time.Now(), Items: []Item{{"tea", 2}}, Tags: []string{"gift", "express"}}
	b := Order{ID: "2", Items: []Item{{"tea", 2}}, Tags: []string{"express", "gift"}}
	if d := DiffOrders(a, b); d != "" {
		t.Errorf("these orders mean the same, but the diff is:\n%s", d)
	}
	if d := DiffOrders(Order{Tags: nil}, Order{Tags: []string{}}); d != "" {
		t.Errorf("nil and empty tags should be equal, but the diff is:\n%s", d)
	}
}

func TestDifferent(t *testing.T) {
	d := DiffOrders(Order{Items: []Item{{"tea", 2}}}, Order{Items: []Item{{"tea", 3}}})
	if !strings.Contains(d, "Qty") {
		t.Errorf("the diff should point at Qty, got %q", d)
	}
	if DiffOrders(Order{Tags: []string{"a"}}, Order{Tags: []string{"b"}}) == "" {
		t.Error("different tags must show up")
	}
	if DiffOrders(Order{Items: []Item{{"a", 1}, {"b", 1}}}, Order{Items: []Item{{"b", 1}, {"a", 1}}}) == "" {
		t.Error("the order of the Items does matter")
	}
}
