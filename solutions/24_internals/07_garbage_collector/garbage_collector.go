// garbage_collector: Taking out the garbage (one possible solution)

package garbagecollector

import "slices"

type ID int

// Heap contains all objects, and which others each of them refers to.
type Heap map[ID][]ID

// Collect removes all objects that can't be reached from the roots. It returns
// them in ascending order.
func (h Heap) Collect(roots []ID) (freed []ID) {
	marked := map[ID]bool{} // grey and black
	var grey []ID
	mark := func(ids []ID) {
		for _, id := range ids {
			if !marked[id] {
				marked[id] = true
				grey = append(grey, id)
			}
		}
	}
	mark(roots)
	for len(grey) > 0 {
		id := grey[len(grey)-1]
		grey = grey[:len(grey)-1]
		mark(h[id]) // now id is black
	}
	for id := range h { // sweep
		if !marked[id] {
			freed = append(freed, id)
			delete(h, id)
		}
	}
	slices.Sort(freed)
	return freed
}
