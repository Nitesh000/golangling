package lru

import (
	"testing"
	"time"
)

func TestBasics(t *testing.T) {
	c := New[string, int](2)
	c.Put("a", 1)
	if v, ok := c.Get("a"); v != 1 || !ok {
		t.Errorf("Get(a) = %d, %t, want 1, true", v, ok)
	}
	if v, ok := c.Get("x"); v != 0 || ok {
		t.Errorf("Get(x) = %d, %t, want 0, false", v, ok)
	}
	c.Put("a", 10)
	if v, _ := c.Get("a"); v != 10 || c.Len() != 1 {
		t.Errorf("after updating a: value %d, Len %d, want 10 and 1", v, c.Len())
	}
}

func TestEviction(t *testing.T) {
	c := New[string, int](2)
	c.Put("a", 1)
	c.Put("b", 2)
	c.Get("a") // now b is the least recently used
	c.Put("c", 3)
	if _, ok := c.Get("b"); ok {
		t.Error("b is still there, but it was used least recently")
	}
	if _, ok := c.Get("a"); !ok {
		t.Error("a was thrown out although it had just been used")
	}
	c.Put("a", 9) // updating counts as using, and needs no room
	c.Put("d", 4)
	if _, ok := c.Get("a"); !ok || c.Len() != 2 {
		t.Errorf("a should have survived; Len = %d, want 2", c.Len())
	}
}

func TestFast(t *testing.T) {
	const n = 50_000
	c := New[int, int](n)
	start := time.Now()
	for i := range 2 * n {
		c.Put(i, i)
		c.Get(i)
	}
	if d := time.Since(start); d > 3*time.Second {
		t.Errorf("took %v: are you searching through all entries?", d)
	}
}
