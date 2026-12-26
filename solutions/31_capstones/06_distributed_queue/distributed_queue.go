// distributed_queue: A job queue for many machines (one possible solution)

package distributedqueue

import (
	"errors"
	"time"
)

var ErrLost = errors.New("this lease is no longer valid")

const MaxAttempts = 3

type Lease struct {
	ID      string
	Payload string
	Attempt int // 1 for the first one
	Receipt int // proof that you are the current borrower
}

type Queue struct {
	Now func() time.Time

	jobs     []*job // in the order they were pushed
	known    map[string]bool
	dead     []string
	receipts int
}

type job struct {
	id, payload string
	attempts    int
	receipt     int // 0 means that nobody has it
	available   time.Time
}

// Push adds a job. A job with an id that was used before is ignored, so a sender who
// isn't sure can simply push again.
func (q *Queue) Push(id, payload string) {
	if q.known[id] {
		return
	}
	if q.known == nil {
		q.known = map[string]bool{}
	}
	q.known[id] = true
	q.jobs = append(q.jobs, &job{id: id, payload: payload, available: q.Now()})
}

// Lease borrows the oldest job that is available, for the time ttl. It returns false
// if there is none. A job that was borrowed MaxAttempts times and came back goes to
// the dead letters instead.
func (q *Queue) Lease(ttl time.Duration) (Lease, bool) {
	now := q.Now()
	for i := 0; i < len(q.jobs); i++ {
		j := q.jobs[i]
		if j.available.After(now) {
			continue
		}
		if j.attempts == MaxAttempts {
			q.bury(i)
			i--
			continue
		}
		q.receipts++
		j.attempts++
		j.receipt, j.available = q.receipts, now.Add(ttl)
		return Lease{j.id, j.payload, j.attempts, j.receipt}, true
	}
	return Lease{}, false
}

// Ack reports success and deletes the job. It returns ErrLost if the lease has expired
// or was finished already.
func (q *Queue) Ack(l Lease) error {
	i, err := q.find(l)
	if err != nil {
		return err
	}
	q.remove(i)
	return nil
}

// Extend makes the lease last until ttl from now, for jobs that take longer. It returns
// ErrLost like Ack.
func (q *Queue) Extend(l Lease, ttl time.Duration) error {
	i, err := q.find(l)
	if err != nil {
		return err
	}
	q.jobs[i].available = q.Now().Add(ttl)
	return nil
}

// Fail reports a failure. The job is available again after 1 second, after its second
// attempt 2 seconds, and so on, twice as long each time. After the last attempt it goes to the
// dead letters. It returns ErrLost like Ack.
func (q *Queue) Fail(l Lease) error {
	i, err := q.find(l)
	if err != nil {
		return err
	}
	j := q.jobs[i]
	if j.attempts == MaxAttempts {
		q.bury(i)
		return nil
	}
	j.receipt = 0
	j.available = q.Now().Add(time.Second << (j.attempts - 1))
	return nil
}

// Dead returns the ids of the dead letters, in the order they died.
func (q *Queue) Dead() []string {
	return append([]string(nil), q.dead...)
}

// find returns the job if the lease is still valid.
func (q *Queue) find(l Lease) (int, error) {
	for i, j := range q.jobs {
		if j.id == l.ID && j.receipt == l.Receipt && j.receipt != 0 && j.available.After(q.Now()) {
			return i, nil
		}
	}
	return 0, ErrLost
}

func (q *Queue) remove(i int) { q.jobs = append(q.jobs[:i], q.jobs[i+1:]...) }

func (q *Queue) bury(i int) {
	q.dead = append(q.dead, q.jobs[i].id)
	q.remove(i)
}
