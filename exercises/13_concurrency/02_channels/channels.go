// channels: Passing notes
//
// A channel hands values from one goroutine to another:
//
//	ch := make(chan string)
//	go func() { ch <- "hi" }()
//	msg := <-ch
//
// The types say who does what: <-chan int can only be received from,
// chan<- int can only be sent to.
//
// YOUR TASK: build a little pipeline out of three stages.
//
// Check it:  go run . check channels
// Stuck?     go run . hint channels

package channels

// Generate sends 0, 1, ... n-1 and then closes the channel.
func Generate(n int) <-chan int {
	// TODO
	return nil
}

// Square reads numbers until in is closed and sends their squares on.
func Square(in <-chan int) <-chan int {
	// TODO
	return nil
}

// Sum adds up everything until in is closed.
func Sum(in <-chan int) int {
	// TODO
	return 0
}
