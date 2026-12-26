package raftkv

import "strings"

type Role string

const (
	Follower  Role = "follower"
	Candidate Role = "candidate"
	Leader    Role = "leader"
)

// Entry is one change: "key=value".
type Entry struct {
	Term int
	Cmd  string
}

type (
	VoteReq struct {
		Term, Candidate     int
		LastIndex, LastTerm int // of the candidate's log
	}
	VoteResp struct {
		Term    int
		Granted bool
	}
	AppendReq struct {
		Term                int
		PrevIndex, PrevTerm int // the entry before the new ones
		Entries             []Entry
		Commit              int // how far the leader's log is committed
	}
	AppendResp struct {
		Term int
		OK   bool
	}
)

// Network delivers a request, or returns false if it or the answer got lost.
type Network interface {
	Vote(from, to int, req VoteReq) (VoteResp, bool)
	Append(from, to int, req AppendReq) (AppendResp, bool)
}

// Node is one machine. On a real one Term, VotedFor and Log are saved to disk before each
// answer, and random timeouts decide when to call Campaign and Replicate.
type Node struct {
	ID, Size int // the nodes are numbered from 0 to Size-1
	Net      Network

	Role     Role
	Term     int
	VotedFor int     // in this term, or -1
	Log      []Entry // starts with an empty entry, so real ones have the index 1, 2, ...
	Commit   int     // everything up to this index is safe

	next, match []int // of a leader: what to send to each node, and what it has
}

func NewNode(id, size int, net Network) *Node {
	return &Node{ID: id, Size: size, Net: net, Role: Follower, VotedFor: -1, Log: []Entry{{}}}
}

func (n *Node) stepDown(term int) { n.Role, n.Term, n.VotedFor = Follower, term, -1 }

// Campaign starts an election and reports whether this node has won it.
func (n *Node) Campaign() bool {
	n.stepDown(n.Term + 1)
	n.Role, n.VotedFor = Candidate, n.ID
	last := len(n.Log) - 1
	votes := 1
	for to := range n.Size {
		if to == n.ID {
			continue
		}
		resp, ok := n.Net.Vote(n.ID, to, VoteReq{n.Term, n.ID, last, n.Log[last].Term})
		if ok && resp.Term > n.Term {
			n.stepDown(resp.Term)
			return false
		}
		if ok && resp.Granted {
			votes++
		}
	}
	if votes <= n.Size/2 {
		return false
	}
	n.Role = Leader
	n.next, n.match = make([]int, n.Size), make([]int, n.Size)
	for i := range n.next {
		n.next[i] = len(n.Log)
	}
	return true
}

// Replicate brings all nodes that can be reached up to date. It is also the heartbeat.
func (n *Node) Replicate() {
	if n.Role != Leader {
		return
	}
	n.match[n.ID] = len(n.Log) - 1
	for to := range n.Size {
		for to != n.ID {
			prev := n.next[to] - 1
			req := AppendReq{n.Term, prev, n.Log[prev].Term, n.Log[prev+1:], n.Commit}
			resp, ok := n.Net.Append(n.ID, to, req)
			if !ok {
				break
			}
			if resp.Term > n.Term {
				n.stepDown(resp.Term)
				return
			}
			if resp.OK {
				n.match[to] = prev + len(req.Entries)
				n.next[to] = n.match[to] + 1
				break
			}
			if prev == 0 {
				break
			}
			n.next[to]-- // the logs differ, try one entry earlier
		}
	}
	n.Commit = CommitIndex(n.Log, n.match, n.Term, n.Commit)
}

// Put stores a value. It returns true once the change is committed.
func (n *Node) Put(key, value string) bool {
	if n.Role != Leader {
		return false
	}
	n.Log = append(n.Log, Entry{n.Term, key + "=" + value})
	index := len(n.Log) - 1
	n.Replicate()
	return n.Role == Leader && n.Commit >= index
}

// Data returns all committed values.
func (n *Node) Data() map[string]string {
	out := map[string]string{}
	for _, e := range n.Log[1 : n.Commit+1] {
		k, v, _ := strings.Cut(e.Cmd, "=")
		out[k] = v
	}
	return out
}
