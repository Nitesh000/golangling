// defer_panic: Quiz: the last words of a function (one possible solution)

package deferpanic

const (
	Answer1 = "210"
	Answer2 = "start"       // the argument was computed at the defer
	Answer3 = "result!"     // changed after return, before the caller gets it
	Answer4 = "panic: boom" // helper is one level too deep for recover
	Answer5 = "panic: second"
)
