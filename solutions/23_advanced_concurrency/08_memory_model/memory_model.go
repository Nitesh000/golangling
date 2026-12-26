// memory_model: Quiz: who sees what, and when? (one possible solution)

package memorymodel

const (
	Answer1 = "no"  // done is a race itself, the loop may even run for ever
	Answer2 = "yes" // a send happens before its receive
	Answer3 = "yes" // unbuffered: the receive happens before the send completes
	Answer4 = "no"  // the buffer has room, so the sender doesn't wait
	Answer5 = "yes" // atomics synchronise
	Answer6 = "no"  // time is not synchronisation
	Answer7 = "yes" // the go statement happens before the goroutine starts
	Answer8 = "no"  // no race, but who gets the lock first?
)
