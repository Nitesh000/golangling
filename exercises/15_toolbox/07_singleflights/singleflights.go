// singleflights: singleflight: ask only once
//
// In the concurrency chapter you built this by hand. The package singleflight
// does it for you, and unlike sync.Once it tries again after an error.
//
// YOUR TASK: write Get. A value in the cache is returned right away. Otherwise
// load is called, once for all callers waiting for that key. Successful
// results go to the cache, errors don't.
//
// Check it:  go run . check singleflights
// Stuck?     go run . hint singleflights

package singleflights

import "sync"

type Loader struct {
	load  func(key string) (string, error)
	cache sync.Map // key -> string
	// TODO: add a singleflight.Group
}

func New(load func(string) (string, error)) *Loader { return &Loader{load: load} }

func (l *Loader) Get(key string) (string, error) {
	// TODO
	return l.load(key)
}
