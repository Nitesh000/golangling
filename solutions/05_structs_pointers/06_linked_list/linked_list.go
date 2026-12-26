// linked_list: Checkpoint: a stack of plates (one possible solution)

package linkedlist

type node struct {
	value string
	next  *node
}

type Stack struct {
	top *node
	n   int
}

// Push puts a value on top.
func (s *Stack) Push(value string) {
	s.top = &node{value: value, next: s.top}
	s.n++
}

// Pop removes the top value. ok is false when the stack is empty.
func (s *Stack) Pop() (value string, ok bool) {
	if s.top == nil {
		return "", false
	}
	value = s.top.value
	s.top = s.top.next
	s.n--
	return value, true
}

// Len is the number of values, without walking through the list.
func (s *Stack) Len() int {
	return s.n
}

// Reverse turns the stack upside down without creating new nodes.
func (s *Stack) Reverse() {
	var prev *node
	for cur := s.top; cur != nil; {
		next := cur.next
		cur.next = prev
		prev, cur = cur, next
	}
	s.top = prev
}
