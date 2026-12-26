package raftkv

import (
	"math/rand/v2"
	"testing"

	"fmt"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// cluster is a network that you can cut.
type cluster struct {
	nodes []*Node
	cut   map[int]bool // these nodes can't be reached
	lose  func() bool
}

func newCluster(size int) *cluster {
	c := &cluster{cut: map[int]bool{}, lose: func() bool { return false }}
	for i := range size {
		c.nodes = append(c.nodes, NewNode(i, size, c))
	}
	return c
}

func (c *cluster) Vote(from, to int, r VoteReq) (VoteResp, bool) {
	if c.cut[from] || c.cut[to] || c.lose() {
		return VoteResp{}, false
	}
	resp := c.nodes[to].HandleVote(r)
	return resp, !c.lose()
}

func (c *cluster) Append(from, to int, r AppendReq) (AppendResp, bool) {
	if c.cut[from] || c.cut[to] || c.lose() {
		return AppendResp{}, false
	}
	r.Entries = append([]Entry(nil), r.Entries...)
	resp := c.nodes[to].HandleAppend(r)
	return resp, !c.lose()
}

func TestElectionAndReplication(t *testing.T) {
	c := newCluster(3)
	require.True(t, c.nodes[0].Campaign())
	assert.True(t, c.nodes[0].Put("a", "1"))
	assert.False(t, c.nodes[1].Put("a", "2"), "only the leader takes changes")
	c.nodes[0].Replicate() // the next heartbeat tells the others what is committed
	for _, n := range c.nodes {
		assert.Equal(t, map[string]string{"a": "1"}, n.Data(), "node %d", n.ID)
	}
}

func TestMinorityCantDoAnything(t *testing.T) {
	c := newCluster(5)
	require.True(t, c.nodes[0].Campaign())
	c.cut[2], c.cut[3], c.cut[4] = true, true, true
	assert.False(t, c.nodes[0].Put("a", "1"), "2 of 5 aren't a majority")
	assert.Empty(t, c.nodes[0].Data())
	assert.False(t, c.nodes[1].Campaign())
	c.cut[2] = false
	c.nodes[0].stepDown(c.nodes[1].Term)
	require.True(t, c.nodes[0].Campaign())
	assert.True(t, c.nodes[0].Put("b", "2"), "3 of 5 are enough")
}

func TestLeaderFails(t *testing.T) {
	c := newCluster(3)
	require.True(t, c.nodes[0].Campaign())
	require.True(t, c.nodes[0].Put("a", "1"))
	c.cut[0] = true
	assert.False(t, c.nodes[0].Put("a", "lost"), "the old leader is alone")
	require.True(t, c.nodes[1].Campaign())
	assert.True(t, c.nodes[1].Put("b", "2"))

	c.cut[0] = false // the old leader comes back
	assert.False(t, c.nodes[0].Put("a", "again"), "there is a newer term")
	assert.Equal(t, Follower, c.nodes[0].Role)
	c.nodes[1].Replicate()
	c.nodes[1].Replicate()
	assert.Equal(t, map[string]string{"a": "1", "b": "2"}, c.nodes[0].Data(), "its own entries were never committed and must go")
}

func TestOneVotePerTerm(t *testing.T) {
	n := NewNode(0, 3, nil)
	assert.True(t, n.HandleVote(VoteReq{Term: 1, Candidate: 1}).Granted)
	assert.True(t, n.HandleVote(VoteReq{Term: 1, Candidate: 1}).Granted, "the answer got lost, and the same candidate asks again")
	assert.False(t, n.HandleVote(VoteReq{Term: 1, Candidate: 2}).Granted, "two leaders in one term")
	assert.True(t, n.HandleVote(VoteReq{Term: 2, Candidate: 2}).Granted)
	resp := n.HandleVote(VoteReq{Term: 1, Candidate: 1})
	assert.False(t, resp.Granted)
	assert.Equal(t, 2, resp.Term, "tell old candidates the new term")
}

func TestVoteOnlyForCompleteLogs(t *testing.T) {
	n := NewNode(0, 3, nil)
	n.Term, n.Log = 3, []Entry{{}, {1, "a=1"}, {3, "b=2"}}
	assert.False(t, n.HandleVote(VoteReq{Term: 4, Candidate: 1, LastIndex: 5, LastTerm: 2}).Granted, "long, but old")
	assert.False(t, n.HandleVote(VoteReq{Term: 5, Candidate: 1, LastIndex: 1, LastTerm: 3}).Granted, "too short")
	assert.True(t, n.HandleVote(VoteReq{Term: 6, Candidate: 1, LastIndex: 2, LastTerm: 3}).Granted)
}

func TestAppendRules(t *testing.T) {
	n := NewNode(0, 3, nil)
	entries := []Entry{{1, "a=1"}, {1, "b=2"}, {1, "c=3"}}
	require.True(t, n.HandleAppend(AppendReq{Term: 1, Entries: entries, Commit: 1}).OK)
	assert.Equal(t, 1, n.Commit)
	require.True(t, n.HandleAppend(AppendReq{Term: 1, Entries: entries[:1], Commit: 1}).OK)
	assert.Len(t, n.Log, 4, "a late message with fewer entries must not delete the newer ones")
	assert.False(t, n.HandleAppend(AppendReq{Term: 1, PrevIndex: 9, PrevTerm: 1}).OK, "there is a gap")
	assert.False(t, n.HandleAppend(AppendReq{Term: 2, PrevIndex: 3, PrevTerm: 2}).OK, "another term at this index")
	assert.False(t, n.HandleAppend(AppendReq{Term: 1}).OK, "an old leader")
	require.True(t, n.HandleAppend(AppendReq{Term: 2, PrevIndex: 1, PrevTerm: 1, Entries: []Entry{{2, "x=9"}}, Commit: 99}).OK)
	assert.Equal(t, []Entry{{}, {1, "a=1"}, {2, "x=9"}}, n.Log, "from the first difference on, the leader is right")
	assert.Equal(t, 2, n.Commit, "not more than what we have from this leader")
	require.True(t, n.HandleAppend(AppendReq{Term: 2, PrevIndex: 1, PrevTerm: 1, Commit: 1}).OK)
	assert.Equal(t, 2, n.Commit, "committed is committed")
}

func TestCommitIndex(t *testing.T) {
	log := []Entry{{}, {1, "a"}, {1, "b"}, {3, "c"}, {3, "d"}}
	assert.Equal(t, 3, CommitIndex(log, []int{4, 3, 3, 0, 0}, 3, 0))
	assert.Equal(t, 0, CommitIndex(log, []int{4, 2, 2, 0, 0}, 3, 0), "index 2 is from term 1. A later leader could still remove it")
	assert.Equal(t, 3, CommitIndex(log, []int{4, 0, 0, 0, 0}, 3, 3), "never back")
	assert.Equal(t, 4, CommitIndex(log, []int{4, 4, 4, 4}, 3, 0))
	assert.Equal(t, 3, CommitIndex(log, []int{4, 4, 3, 3}, 3, 0), "2 of 4 aren't a majority")
}

// TestChaos cuts nodes, loses messages and starts elections at random. Whatever was
// confirmed once must never change or disappear.
func TestChaos(t *testing.T) {
	for seed := range uint64(200) {
		rng := rand.New(rand.NewPCG(seed, 1))
		c := newCluster(5)
		c.lose = func() bool { return rng.IntN(10) == 0 }
		committed := map[int]Entry{}
		for step := range 300 {
			n := c.nodes[rng.IntN(5)]
			switch rng.IntN(10) {
			case 0:
				c.cut[n.ID] = !c.cut[n.ID]
			case 1:
				n.Campaign()
			case 2, 3:
				n.Replicate()
			default:
				n.Put("k", fmt.Sprint(step))
			}
			for _, n := range c.nodes {
				for i := 1; i <= n.Commit; i++ {
					if old, ok := committed[i]; ok && old != n.Log[i] {
						t.Fatalf("seed %d, step %d: entry %d was committed as %v, but node %d has %v", seed, step, i, old, n.ID, n.Log[i])
					}
					committed[i] = n.Log[i]
				}
			}
		}
		if seed == 0 && len(committed) == 0 {
			t.Fatal("nothing was ever committed")
		}
	}
}
