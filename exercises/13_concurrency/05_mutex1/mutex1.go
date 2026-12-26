// mutex1: Bug hunt: lost votes
//
// 1000 people vote at the same time, and some votes vanish. This is a data
// race: the nastiest kind of bug, because it only shows up sometimes. Go has a
// detector for it, and the check for this exercise switches it on:
//
//	go test -race
//
// YOUR TASK: make the ballot box safe for use by many goroutines.
//
// Check it:  go run . check mutex1
// Stuck?     go run . hint mutex1

package mutex1

type Ballot struct {
	votes map[string]int
}

func New() *Ballot { return &Ballot{votes: map[string]int{}} }

func (b *Ballot) Vote(name string) {
	b.votes[name]++
}

func (b *Ballot) Count(name string) int {
	return b.votes[name]
}

// Results returns all counts. The caller may keep and change the map.
func (b *Ballot) Results() map[string]int {
	return b.votes
}
