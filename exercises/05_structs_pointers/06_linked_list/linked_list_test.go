package linkedlist

import (
	"strings"
	"testing"
)

func filled() *Stack {
	s := &Stack{}
	for _, v := range []string{"a", "b", "c"} {
		s.Push(v)
	}
	return s
}

func drain(s *Stack) string {
	var out []string
	for range 10 {
		v, ok := s.Pop()
		if !ok {
			break
		}
		out = append(out, v)
	}
	return strings.Join(out, " ")
}

func TestPushPop(t *testing.T) {
	s := filled()
	if s.Len() != 3 {
		t.Errorf("Len after three pushes = %d, want 3", s.Len())
	}
	if got := drain(s); got != "c b a" {
		t.Errorf("popped %q, want %q", got, "c b a")
	}
	if s.Len() != 0 {
		t.Errorf("Len of the emptied stack = %d, want 0", s.Len())
	}
	if v, ok := s.Pop(); ok || v != "" {
		t.Errorf("Pop on an empty stack = %q, %t, want \"\", false", v, ok)
	}
}

func TestReverse(t *testing.T) {
	s := filled()
	s.Reverse()
	if got := drain(s); got != "a b c" {
		t.Errorf("after Reverse, popped %q, want %q", got, "a b c")
	}
	empty := &Stack{}
	empty.Reverse() // must not crash
}
