// singleflights: singleflight: ask only once (one possible solution)

package singleflights

import (
	"sync"

	"golang.org/x/sync/singleflight"
)

type Loader struct {
	load    func(key string) (string, error)
	cache   sync.Map // key -> string
	flights singleflight.Group
}

func New(load func(string) (string, error)) *Loader { return &Loader{load: load} }

func (l *Loader) Get(key string) (string, error) {
	if v, ok := l.cache.Load(key); ok {
		return v.(string), nil
	}
	v, err, _ := l.flights.Do(key, func() (any, error) {
		// Another flight may have landed since we looked.
		if v, ok := l.cache.Load(key); ok {
			return v, nil
		}
		v, err := l.load(key)
		if err != nil {
			return nil, err
		}
		l.cache.Store(key, v)
		return v, nil
	})
	if err != nil {
		return "", err
	}
	return v.(string), nil
}
