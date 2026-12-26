// raft_kv: The final boss: Raft
//
// Several machines have to agree, although any of them can fail and messages get lost.
// Raft solves that, and etcd, and with it all of Kubernetes, is built on it:
//
//	1. The nodes elect a leader. Time is divided into terms, with one leader at most.
//	2. The leader appends every change to its log and sends it to the others.
//	3. Once a majority has an entry, it is committed: it will never get lost.
//
// node.go contains the active part: campaigning, sending, and the key-value store on
// top. What is missing are the rules that keep the data safe, and they are the heart of
// it all. If you can do this, there is not much left in Go that can scare you.
//
// YOUR TASK: write the three functions. The hints follow the paper.
//
// Check it:  go run . check raft_kv
// Stuck?     go run . hint raft_kv

package raftkv

// HandleVote answers a candidate who wants to be elected.
func (n *Node) HandleVote(req VoteReq) VoteResp {
	// TODO
	return VoteResp{Term: n.Term}
}

// HandleAppend takes over entries from the leader. OK is false if the term is old, or if
// the log doesn't match at PrevIndex. The leader then tries again further back.
func (n *Node) HandleAppend(req AppendReq) AppendResp {
	// TODO
	return AppendResp{Term: n.Term}
}

// CommitIndex returns up to which index the log of a leader is committed. match has one
// number per node, the leader included: the last index that this node surely has.
// commit is the value so far, and the result is never lower.
func CommitIndex(log []Entry, match []int, term, commit int) int {
	// TODO
	return commit
}
