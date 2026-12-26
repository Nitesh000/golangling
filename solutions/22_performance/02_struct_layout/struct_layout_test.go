package structlayout

import (
	"testing"
	"unsafe"
)

func TestSizes(t *testing.T) {
	if unsafe.Sizeof(uintptr(0)) != 8 {
		t.Skip("this quiz is about 64-bit machines")
	}
	var s string
	var sl []int
	for _, q := range []struct {
		name           string
		answer, actual int
	}{
		{"Wasteful", SizeWasteful, int(unsafe.Sizeof(Wasteful{}))},
		{"Compact", SizeCompact, int(unsafe.Sizeof(Compact{}))},
		{"Mixed", SizeMixed, int(unsafe.Sizeof(Mixed{}))},
		{"string", SizeString, int(unsafe.Sizeof(s))},
		{"slice", SizeSlice, int(unsafe.Sizeof(sl))},
		{"struct{}", SizeEmpty, int(unsafe.Sizeof(struct{}{}))},
	} {
		t.Run(q.name, func(t *testing.T) {
			if q.answer != q.actual {
				t.Errorf("%d bytes is not it. Draw the fields on paper, including the gaps", q.answer)
			}
		})
	}
}
