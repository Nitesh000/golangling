// aliasing: Bug hunt: the haunted playlist (one possible solution)

package aliasing

import "slices"

// Reversed returns the songs in opposite order. The input must stay as it is.
func Reversed(songs []string) []string {
	out := slices.Clone(songs)
	for i, j := 0, len(out)-1; i < j; i, j = i+1, j-1 {
		out[i], out[j] = out[j], out[i]
	}
	return out
}

// Extend returns base plus one more song.
func Extend(base []string, song string) []string {
	return append(slices.Clone(base), song)
}
