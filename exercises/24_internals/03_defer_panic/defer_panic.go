// defer_panic: Quiz: the last words of a function
//
// Each goroutine keeps a list of its deferred calls. At the end of a function, or
// when a panic comes by, they run from the newest to the oldest. recover stops
// the panic, but only under certain conditions.
//
// YOUR TASK: predict the text that each puzzle in defer_panic_test.go returns. If a
// panic gets out, the text is "panic: " and its value.
//
// Check it:  go run . check defer_panic
// Stuck?     go run . hint defer_panic

package deferpanic

const (
	Answer1 = "?"
	Answer2 = "?"
	Answer3 = "?"
	Answer4 = "?"
	Answer5 = "?"
)
