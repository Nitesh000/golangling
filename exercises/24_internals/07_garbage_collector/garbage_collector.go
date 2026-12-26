// garbage_collector: Taking out the garbage
//
// Go frees memory for you. An object is alive if you can get to it from a root: a
// global variable, or a variable on some stack. Go marks these while your program
// goes on running, and stops it only for tiny moments.
//
// Two settings matter in production. GOGC=100 means: collect when the heap has
// doubled. GOMEMLIMIT=900MiB makes it work harder near the limit of your container.
// GODEBUG=gctrace=1 shows each collection. But best of all is less garbage.
//
// YOUR TASK: write the collector for this little heap.
//
// Check it:  go run . check garbage_collector
// Stuck?     go run . hint garbage_collector

package garbagecollector

type ID int

// Heap contains all objects, and which others each of them refers to.
type Heap map[ID][]ID

// Collect removes all objects that can't be reached from the roots. It returns
// them in ascending order.
func (h Heap) Collect(roots []ID) (freed []ID) {
	// TODO
	return nil
}
