// raft_kv: The final boss: Raft (one possible solution)

package raftkv

import "slices"

// HandleVote answers a candidate who wants to be elected.
func (n *Node) HandleVote(req VoteReq) VoteResp {
	if req.Term > n.Term {
		n.stepDown(req.Term)
	}
	last := len(n.Log) - 1
	upToDate := req.LastTerm > n.Log[last].Term || req.LastTerm == n.Log[last].Term && req.LastIndex >= last
	if req.Term < n.Term || !upToDate || n.VotedFor != -1 && n.VotedFor != req.Candidate {
		return VoteResp{Term: n.Term}
	}
	n.VotedFor = req.Candidate
	return VoteResp{Term: n.Term, Granted: true}
}

// HandleAppend takes over entries from the leader. OK is false if the term is old, or if
// the log doesn't match at PrevIndex. The leader then tries again further back.
func (n *Node) HandleAppend(req AppendReq) AppendResp {
	if req.Term < n.Term {
		return AppendResp{Term: n.Term}
	}
	if req.Term > n.Term {
		n.stepDown(req.Term)
	}
	n.Role = Follower
	if req.PrevIndex >= len(n.Log) || n.Log[req.PrevIndex].Term != req.PrevTerm {
		return AppendResp{Term: n.Term}
	}
	for i, e := range req.Entries {
		at := req.PrevIndex + 1 + i
		if at < len(n.Log) && n.Log[at].Term == e.Term {
			continue // we have this one already
		}
		n.Log = append(slices.Clone(n.Log[:at]), req.Entries[i:]...)
		break
	}
	n.Commit = max(n.Commit, min(req.Commit, req.PrevIndex+len(req.Entries)))
	return AppendResp{Term: n.Term, OK: true}
}

// CommitIndex returns up to which index the log of a leader is committed. match has one
// number per node, the leader included: the last index that this node surely has.
// commit is the value so far, and the result is never lower.
func CommitIndex(log []Entry, match []int, term, commit int) int {
	sorted := slices.Sorted(slices.Values(match))
	n := sorted[(len(sorted)-1)/2] // a majority has at least this one
	if n > commit && log[n].Term == term {
		return n
	}
	return commit
}
