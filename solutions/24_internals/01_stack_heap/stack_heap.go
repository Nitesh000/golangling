// stack_heap: Quiz: stack or heap? (one possible solution)

package stackheap

const (
	Answer1 = 0 // the struct is copied to the caller
	Answer2 = 1 // the pointer leaves the function, so the value must outlive it
	Answer3 = 0 // the pointer goes only DOWN, to a function that doesn't keep it
	Answer4 = 1 // the interface lives on in a global variable
	Answer5 = 1 // a size only known at run time, and the slice is returned
)
