// open_modes: Quiz: what's left in the file? (one possible solution)

package openmodes

const (
	Answer1 = "HEYlo world"    // writing starts at 0 and replaces 3 bytes
	Answer2 = "HEY"            // os.Create empties an existing file
	Answer3 = "hello worldHEY" // O_APPEND writes at the end
	Answer4 = ""               // the position is already behind the text
)
