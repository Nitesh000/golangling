// deadlock: Bug hunt: everybody waits
//
// Both functions hang forever. Before you change anything, find out for each
// goroutine what it is waiting for.
//
// YOUR TASK: fix them.
//
// Check it:  go run . check deadlock
// Stuck?     go run . hint deadlock

package deadlock

import "sync"

// FirstError runs all jobs at the same time and returns the first error that
// comes in, or nil when all succeed.
func FirstError(jobs []func() error) error {
	results := make(chan error)
	for _, job := range jobs {
		results <- job()
	}
	for range jobs {
		if err := <-results; err != nil {
			return err
		}
	}
	return nil
}

// Merge forwards everything from all inputs to one channel, which is closed
// when all inputs are.
func Merge(inputs ...<-chan int) <-chan int {
	out := make(chan int)
	var wg sync.WaitGroup
	for _, in := range inputs {
		wg.Go(func() {
			for v := range in {
				out <- v
			}
		})
	}
	wg.Wait()
	close(out)
	return out
}
