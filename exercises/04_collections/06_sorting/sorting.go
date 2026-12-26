// sorting: Leaderboard
//
// The slices, maps and cmp packages do the everyday work on collections.
//
// YOUR TASK: finish both functions. Struct types are next chapter's topic;
// here you only need to know that p.Name and p.Score read a player's fields.
//
// Check it:  go run . check sorting
// Stuck?     go run . hint sorting

package sorting

type Player struct {
	Name  string
	Score int
}

// Rank sorts players by score, highest first. Equal scores are ordered by
// name, A to Z.
func Rank(players []Player) {
	// TODO
}

// Names returns the keys of scores in alphabetical order. Looping over a map
// gives a different order every time, on purpose!
func Names(scores map[string]int) []string {
	// TODO
	return nil
}
