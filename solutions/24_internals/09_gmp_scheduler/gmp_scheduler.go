// gmp_scheduler: Checkpoint: your own scheduler (one possible solution)

package gmpscheduler

type G string

const (
	localSize    = 4  // 256 in the real one
	globalPeriod = 61 // this is really the number that Go uses
)

type Scheduler struct {
	local  [][]G
	global []G
	ticks  []int
}

func New(procs int) *Scheduler {
	return &Scheduler{local: make([][]G, procs), ticks: make([]int, procs)}
}

// Go adds a goroutine that was started on P number p, at the end of p's own queue.
// If that has localSize entries already, the older half of them first moves to
// the end of the global queue.
func (s *Scheduler) Go(p int, g G) {
	if len(s.local[p]) == localSize {
		s.global = append(s.global, s.local[p][:localSize/2]...)
		s.local[p] = append([]G(nil), s.local[p][localSize/2:]...)
	}
	s.local[p] = append(s.local[p], g)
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
	s.ticks[p]++
	if s.ticks[p]%globalPeriod == 0 && len(s.global) > 0 {
		return pop(&s.global)
	}
	if len(s.local[p]) > 0 {
		return pop(&s.local[p])
	}
	if len(s.global) > 0 {
		return pop(&s.global)
	}
	for i := 1; i < len(s.local); i++ {
		victim := (p + i) % len(s.local)
		if n := len(s.local[victim]); n > 0 {
			half := (n + 1) / 2
			s.local[p] = append(s.local[p], s.local[victim][:half]...)
			s.local[victim] = s.local[victim][half:]
			return pop(&s.local[p])
		}
	}
	return "", false
}

func pop(q *[]G) (G, bool) {
	g := (*q)[0]
	*q = (*q)[1:]
	return g, true
}
