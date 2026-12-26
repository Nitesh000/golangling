// worker_pool: Many jobs, few workers (one possible solution)

package workerpool

import "sync"

func Process[J, R any](jobs []J, workers int, work func(J) R) []R {
	out := make([]R, len(jobs))
	queue := make(chan int) // indexes into jobs
	var wg sync.WaitGroup
	for range workers {
		wg.Go(func() {
			for i := range queue {
				out[i] = work(jobs[i])
			}
		})
	}
	for i := range jobs {
		queue <- i
	}
	close(queue)
	wg.Wait()
	return out
}
