// stack_heap: Quiz: stack or heap?
//
// Each goroutine has a stack: fast, and cleaned up by itself. Everything that
// outlives its function "escapes" to the heap, where the garbage collector has to
// deal with it. The compiler decides, and it tells you why:
//
//	go build -gcflags=-m ./exercises/24_internals/01_stack_heap
//
// It also shows what is inlined. An inlined function has no stack frame of its own,
// so even a returned pointer may stay on the stack. (//go:noinline in the test
// turns that off, to keep things simple.)
//
// YOUR TASK: how many heap allocations does each function in stack_heap_test.go
// cause per call? 0 or 1.
//
// Check it:  go run . check stack_heap
// Stuck?     go run . hint stack_heap

package stackheap

const (
	Answer1 = -1
	Answer2 = -1
	Answer3 = -1
	Answer4 = -1
	Answer5 = -1
)
