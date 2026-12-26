// consistent_hash: Who stores what?
//
// Ten cache servers share the keys. The obvious rule is hash(key) % 10. Then one
// server fails, the rule becomes % 9, and nearly EVERY key moves to another server.
// The cache is empty, and the database behind it drowns.
//
// Consistent hashing places the servers on a ring, each at many points. A key
// belongs to the next point clockwise. If a server disappears, only its own keys
// move.
//
// YOUR TASK: write the ring.
//
// Check it:  go run . check consistent_hash
// Stuck?     go run . hint consistent_hash

package consistenthash

type Ring struct {
	// TODO
}

func (r *Ring) Add(server string) {
	// TODO
}

func (r *Ring) Remove(server string) {
	// TODO
}

// Get returns the server for a key, or "" if there are none.
func (r *Ring) Get(key string) string {
	// TODO
	return ""
}
