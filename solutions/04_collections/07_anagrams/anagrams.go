// anagrams: Checkpoint: anagram detective (one possible solution)

package anagrams

import (
	"cmp"
	"slices"
	"strings"
)

func Group(words []string) [][]string {
	groups := map[string][]string{}
	for _, w := range words {
		letters := []rune(strings.ToLower(w))
		slices.Sort(letters)
		key := string(letters)
		groups[key] = append(groups[key], w)
	}
	var out [][]string
	for _, g := range groups {
		if len(g) > 1 {
			slices.Sort(g)
			out = append(out, g)
		}
	}
	slices.SortFunc(out, func(a, b []string) int { return cmp.Compare(a[0], b[0]) })
	return out
}
