// signatures: Say what you take and give
//
// A function lists the types it takes and the type it returns:
//
//	func Add(a int, b int) int { return a + b }
//
// YOUR TASK: repair the three functions. Let the errors guide you.
//
// Check it:  go run . check signatures
// Stuck?     go run . hint signatures

package signatures

// Double returns n times two.
func Double(n int) {
	return n * 2
}

// Area multiplies width and height.
func Area(width, height) int {
	return width * height
}

// Greet returns "Hi, " followed by the name.
func Greet(name string) string {
	"Hi, " + name
}
