// fsnotifies: fsnotify: know when a file changes (one possible solution)

package fsnotifies

import (
	"context"
	"maps"
	"path/filepath"
	"slices"
	"time"

	"github.com/fsnotify/fsnotify"
)

const quiet = 100 * time.Millisecond

type Watcher struct {
	fw  *fsnotify.Watcher
	ext string
}

// New starts watching the files in dir that have the extension ext (".go").
func New(dir, ext string) (*Watcher, error) {
	fw, err := fsnotify.NewWatcher()
	if err != nil {
		return nil, err
	}
	if err := fw.Add(dir); err != nil {
		fw.Close()
		return nil, err
	}
	return &Watcher{fw: fw, ext: ext}, nil
}

// Run calls onChange with the sorted names of the changed files, without their
// folder, each time it has been quiet for a moment after a change. It returns
// nil when ctx is done, and closes the watcher.
func (w *Watcher) Run(ctx context.Context, onChange func(names []string)) error {
	defer w.fw.Close()
	changed := map[string]bool{}
	timer := time.NewTimer(quiet)
	timer.Stop()
	for {
		select {
		case <-ctx.Done():
			return nil
		case ev := <-w.fw.Events:
			// Chmod events are noise, often caused by virus scanners.
			if filepath.Ext(ev.Name) == w.ext && ev.Op != fsnotify.Chmod {
				changed[filepath.Base(ev.Name)] = true
				timer.Reset(quiet)
			}
		case err := <-w.fw.Errors:
			return err
		case <-timer.C:
			onChange(slices.Sorted(maps.Keys(changed)))
			clear(changed)
		}
	}
}
