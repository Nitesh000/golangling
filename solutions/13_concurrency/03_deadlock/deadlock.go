// deadlock: Bug hunt: everybody waits (one possible solution)

package deadlock

import "sync"

// FirstError runs all jobs at the same time and returns the first error that
// comes in, or nil when all succeed.
func FirstError(jobs []func() error) error {
	results := make(chan error, len(jobs)) // room for all: no sender ever blocks
	for _, job := range jobs {
		go func() { results <- job() }()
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
	go func() {
		wg.Wait()
		close(out)
	}()
	return out
}
