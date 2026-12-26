// maps1: The gopher phone book (one possible solution)

package maps1

// Lookup returns the number of name, or "unknown" if it isn't in the book.
func Lookup(book map[string]string, name string) string {
	if number, ok := book[name]; ok {
		return number
	}
	return "unknown"
}

// WordCount counts how often each word appears.
func WordCount(words []string) map[string]int {
	counts := map[string]int{}
	for _, w := range words {
		counts[w]++
	}
	return counts
}

// Rename moves an entry to a new key. It reports false, changing nothing, when
// there is no entry called from.
func Rename(book map[string]string, from, to string) bool {
	number, ok := book[from]
	if !ok {
		return false
	}
	delete(book, from)
	book[to] = number
	return true
}
