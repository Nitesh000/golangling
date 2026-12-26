// iface_eface: Quiz: two words in a box (one possible solution)

package ifaceeface

const (
	Answer1 = "16"    // two words of 8 bytes, whatever is inside
	Answer2 = "false" // the type is *int, so it isn't nil
	Answer3 = "false" // int and int64 are different types
	Answer4 = "panic" // the types are equal, but slices can't be compared
	Answer5 = "true"  // two pointers to the same variable
)
