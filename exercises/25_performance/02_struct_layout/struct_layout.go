// struct_layout: Quiz: how big is it?
//
// Computers fetch memory in chunks, so the ORDER of struct fields can change
// how much memory a million records take.
//
// YOUR TASK: predict the sizes in bytes on a 64-bit machine. bool takes 1,
// int32 takes 4, int64 and pointers take 8.
//
// Check it:  go run . check struct_layout
// Stuck?     go run . hint struct_layout

package structlayout

type Wasteful struct {
	A bool
	B int64
	C bool
}

type Compact struct {
	B int64
	A bool
	C bool
}

type Mixed struct {
	A int32
	B int64
	C int32
}

const (
	SizeWasteful = 0
	SizeCompact  = 0
	SizeMixed    = 0
	SizeString   = 0  // the string itself, without its characters
	SizeSlice    = 0  // the slice itself, without its elements
	SizeEmpty    = -1 // struct{}
)
