// maps1: The gopher phone book
//
// A map finds a value by its key:
//
//	ages := map[string]int{"Ada": 36}
//	ages["Bob"] = 41
//	age, ok := ages["Cleo"]   // 0, false
//	delete(ages, "Bob")
//
// YOUR TASK: write the three functions.
//
// Check it:  go run . check maps1
// Stuck?     go run . hint maps1

package maps1

// Lookup returns the number of name, or "unknown" if it isn't in the book.
func Lookup(book map[string]string, name string) string {
	// TODO
	return ""
}

// WordCount counts how often each word appears.
func WordCount(words []string) map[string]int {
	var counts map[string]int
	// TODO
	return counts
}

// Rename moves an entry to a new key. It reports false, changing nothing, when
// there is no entry called from.
func Rename(book map[string]string, from, to string) bool {
	// TODO
	return false
}
