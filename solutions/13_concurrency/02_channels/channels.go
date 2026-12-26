// channels: Passing notes (one possible solution)

package channels

// Generate sends 0, 1, ... n-1 and then closes the channel.
func Generate(n int) <-chan int {
	ch := make(chan int)
	go func() {
		defer close(ch)
		for i := range n {
			ch <- i
		}
	}()
	return ch
}

// Square reads numbers until in is closed and sends their squares on.
func Square(in <-chan int) <-chan int {
	out := make(chan int)
	go func() {
		defer close(out)
		for v := range in {
			out <- v * v
		}
	}()
	return out
}

// Sum adds up everything until in is closed.
func Sum(in <-chan int) int {
	total := 0
	for v := range in {
		total += v
	}
	return total
}
