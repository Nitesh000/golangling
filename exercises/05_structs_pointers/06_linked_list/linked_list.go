// linked_list: Checkpoint: a stack of plates
//
// Checkpoint! Build a stack (last in, first out) out of linked nodes. Each
// node points at the one below it, and nil marks the bottom.
//
//	top -> [c] -> [b] -> [a] -> nil
//
// YOUR TASK: complete the methods. Don't use a slice to store the values.
//
// Check it:  go run . check linked_list
// Stuck?     go run . hint linked_list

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
	// TODO
}

// Pop removes the top value. ok is false when the stack is empty.
func (s *Stack) Pop() (value string, ok bool) {
	// TODO
	return "", false
}

// Len is the number of values, without walking through the list.
func (s *Stack) Len() int {
	// TODO
	return 0
}

// Reverse turns the stack upside down without creating new nodes.
func (s *Stack) Reverse() {
	// TODO
}
