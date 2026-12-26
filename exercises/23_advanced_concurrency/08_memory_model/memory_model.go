// memory_model: Quiz: who sees what, and when?
//
// Compilers and processors change the order of your instructions, as long as ONE
// goroutine can't notice. Others can. The Go memory model says when a goroutine is
// guaranteed to see what another one has written: if the write "happens before"
// the read. Everything else is a data race, and the result can be anything.
//
// In each snippet x starts as 0. YOUR TASK: is it GUARANTEED that 1 is printed?
// Answer "yes" or "no".
//
// Check it:  go run . check memory_model
// Stuck?     go run . hint memory_model

package memorymodel

const (
	// go func() { x = 1; done = true }()
	// for !done {}
	// print(x)
	Answer1 = "?"

	// ch := make(chan int)
	// go func() { x = 1; ch <- 0 }()
	// <-ch
	// print(x)
	Answer2 = "?"

	// ch := make(chan int)
	// go func() { x = 1; <-ch }()
	// ch <- 0
	// print(x)
	Answer3 = "?"

	// ch := make(chan int, 1)
	// go func() { x = 1; <-ch }()
	// ch <- 0
	// print(x)
	Answer4 = "?"

	// var ready atomic.Bool
	// go func() { x = 1; ready.Store(true) }()
	// for !ready.Load() {}
	// print(x)
	Answer5 = "?"

	// go func() { x = 1 }()
	// time.Sleep(time.Hour)
	// print(x)
	Answer6 = "?"

	// x = 1
	// go func() { print(x) }()
	Answer7 = "?"

	// var mu sync.Mutex
	// go func() { mu.Lock(); x = 1; mu.Unlock() }()
	// mu.Lock(); print(x); mu.Unlock()
	Answer8 = "?"
)
