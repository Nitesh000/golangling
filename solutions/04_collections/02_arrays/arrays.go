// arrays: Quiz: copy or share? (one possible solution)

package arrays

const (
	Answer1 = 1  // b is a full copy of the array
	Answer2 = 99 // both slices look at the same elements
	Answer3 = 1  // v is a copy of each element
	Answer4 = 77 // the append had room, so it wrote into s
)
