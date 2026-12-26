// worker_pool: Many jobs, few workers
//
// A classic: a fixed number of workers share a queue of jobs.
//
// YOUR TASK: Process calls work for every job, with at most `workers` calls at
// the same time, and returns the results in the order of the jobs.
//
// Check it:  go run . check worker_pool
// Stuck?     go run . hint worker_pool

package workerpool

func Process[J, R any](jobs []J, workers int, work func(J) R) []R {
	// TODO
	return nil
}
