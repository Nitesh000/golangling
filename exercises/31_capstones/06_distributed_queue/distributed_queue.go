// distributed_queue: A job queue for many machines
//
// The job queue from before lived in one program. In a real system workers run on
// many machines, and any of them can vanish at any moment. This is how SQS and
// similar services handle that:
//
//	1. A worker doesn't take a job, it borrows it: for 30 seconds nobody else sees it.
//	2. When it is done, it says so (Ack), and the job is deleted.
//	3. If it doesn't say anything, the job comes back by itself.
//	4. A job that fails again and again goes to the dead letters, for humans to see.
//
// YOUR TASK: write the broker. A second one behind the network would call it through
// HTTP or gRPC, but that is only plumbing. The rules are the interesting part.
//
// Check it:  go run . check distributed_queue
// Stuck?     go run . hint distributed_queue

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

	// TODO
}

// Push adds a job. A job with an id that was used before is ignored, so a sender who
// isn't sure can simply push again.
func (q *Queue) Push(id, payload string) {
	// TODO
}

// Lease borrows the oldest job that is available, for the time ttl. It returns false
// if there is none. A job that was borrowed MaxAttempts times and came back goes to
// the dead letters instead.
func (q *Queue) Lease(ttl time.Duration) (Lease, bool) {
	// TODO
	return Lease{}, false
}

// Ack reports success and deletes the job. It returns ErrLost if the lease has expired
// or was finished already.
func (q *Queue) Ack(l Lease) error {
	// TODO
	return nil
}

// Extend makes the lease last until ttl from now, for jobs that take longer. It returns
// ErrLost like Ack.
func (q *Queue) Extend(l Lease, ttl time.Duration) error {
	// TODO
	return nil
}

// Fail reports a failure. The job is available again after 1 second, after its second
// attempt 2 seconds, and so on, twice as long each time. After the last attempt it goes to the
// dead letters. It returns ErrLost like Ack.
func (q *Queue) Fail(l Lease) error {
	// TODO
	return nil
}

// Dead returns the ids of the dead letters, in the order they died.
func (q *Queue) Dead() []string {
	// TODO
	return nil
}
