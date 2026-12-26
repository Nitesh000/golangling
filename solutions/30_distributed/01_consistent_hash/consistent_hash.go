// consistent_hash: Who stores what? (one possible solution)

package consistenthash

import (
	"cmp"
	"crypto/sha256"
	"encoding/binary"
	"fmt"
	"slices"
	"sort"
)

const pointsPerServer = 200

type point struct {
	hash   uint64
	server string
}

type Ring struct {
	points []point // sorted by hash
}

func (r *Ring) Add(server string) {
	for i := range pointsPerServer {
		r.points = append(r.points, point{hash(fmt.Sprintf("%s#%d", server, i)), server})
	}
	slices.SortFunc(r.points, func(a, b point) int { return cmp.Compare(a.hash, b.hash) })
}

func (r *Ring) Remove(server string) {
	r.points = slices.DeleteFunc(r.points, func(p point) bool { return p.server == server })
}

// Get returns the server for a key, or "" if there are none.
func (r *Ring) Get(key string) string {
	if len(r.points) == 0 {
		return ""
	}
	h := hash(key)
	i := sort.Search(len(r.points), func(i int) bool { return r.points[i].hash >= h })
	return r.points[i%len(r.points)].server
}

func hash(s string) uint64 {
	sum := sha256.Sum256([]byte(s))
	return binary.BigEndian.Uint64(sum[:8])
}
