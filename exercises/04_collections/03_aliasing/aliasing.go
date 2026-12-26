// aliasing: Bug hunt: the haunted playlist
//
// Users complain: "I made a shuffled copy of my playlist and the original
// changed too!" and "my two party mixes got mixed up!"
//
// This is the most common slice bug in production Go code.
//
// YOUR TASK: fix both functions so they never touch their input.
//
// Check it:  go run . check aliasing
// Stuck?     go run . hint aliasing

package aliasing

// Reversed returns the songs in opposite order. The input must stay as it is.
func Reversed(songs []string) []string {
	out := songs
	for i, j := 0, len(out)-1; i < j; i, j = i+1, j-1 {
		out[i], out[j] = out[j], out[i]
	}
	return out
}

// Extend returns base plus one more song.
func Extend(base []string, song string) []string {
	return append(base, song)
}
