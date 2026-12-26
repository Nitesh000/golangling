// sorting: Leaderboard (one possible solution)

package sorting

import (
	"cmp"
	"maps"
	"slices"
)

type Player struct {
	Name  string
	Score int
}

// Rank sorts players by score, highest first. Equal scores are ordered by
// name, A to Z.
func Rank(players []Player) {
	slices.SortFunc(players, func(a, b Player) int {
		return cmp.Or(
			cmp.Compare(b.Score, a.Score),
			cmp.Compare(a.Name, b.Name),
		)
	})
}

// Names returns the keys of scores in alphabetical order. Looping over a map
// gives a different order every time, on purpose!
func Names(scores map[string]int) []string {
	return slices.Sorted(maps.Keys(scores))
}
