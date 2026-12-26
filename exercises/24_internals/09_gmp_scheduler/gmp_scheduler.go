// gmp_scheduler: Checkpoint: your own scheduler
//
// How do a million goroutines run on 8 threads? Go calls it GMP:
//
//	G  goroutine: a function with its stack, starting at 2 KB
//	M  machine:   an operating system thread
//	P  processor: the right to run Go code, there are GOMAXPROCS of them
//
// Each P has its own queue, so they hardly ever fight for a lock. A P without work
// steals half of another one's queue. When a G blocks in a system call, its M is
// left behind, and the P goes on with another M.
//
// YOUR TASK: write these rules. There are no threads here. You only decide what
// each P runs next.
//
// Check it:  go run . check gmp_scheduler
// Stuck?     go run . hint gmp_scheduler

package gmpscheduler

type G string

const (
	localSize    = 4  // 256 in the real one
	globalPeriod = 61 // this is really the number that Go uses
)

type Scheduler struct {
	// TODO
}

func New(procs int) *Scheduler {
	// TODO
	return &Scheduler{}
}

// Go adds a goroutine that was started on P number p, at the end of p's own queue.
// If that has localSize entries already, the older half of them first moves to
// the end of the global queue.
func (s *Scheduler) Go(p int, g G) {
	// TODO
}

// Next returns what p runs next, or false if there is no work anywhere:
//
//  1. On every 61st call for this p: the first of the global queue, if there is
//     one. Otherwise busy Ps would never look there.
//  2. The first of p's own queue.
//  3. The first of the global queue.
//  4. Stolen work. The victim is the first P after p (going around) that has any.
//     p takes the older half of its queue, rounded up, runs the first of these
//     and keeps the others in its own queue.
func (s *Scheduler) Next(p int) (g G, ok bool) {
	// TODO
	return "", false
}
