// struct_layout: Quiz: how big is it? (one possible solution)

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
	SizeWasteful = 24 // 1 +7 padding, 8, 1 +7 padding
	SizeCompact  = 16 // 8, 1, 1 +6 padding
	SizeMixed    = 24 // 4 +4 padding, 8, 4 +4 padding
	SizeString   = 16 // pointer, length
	SizeSlice    = 24 // pointer, length, capacity
	SizeEmpty    = 0  // that's why map[K]struct{} makes a good set
)
