// fsnotifies: fsnotify: know when a file changes
//
// Hot reload, live preview, build tools: they all want to know when a file
// changes. The operating system can tell you, and fsnotify is the package that
// asks it, on Linux, macOS and Windows alike.
//
// The catch: saving a file once often causes several events. So wait until it
// has been quiet for a moment, and then report once. This is called debouncing.
//
// YOUR TASK: write New and Run.
//
// Check it:  go run . check fsnotifies
// Stuck?     go run . hint fsnotifies

package fsnotifies

import (
	"context"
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
	// TODO
	return &Watcher{ext: ext}, nil
}

// Run calls onChange with the sorted names of the changed files, without their
// folder, each time it has been quiet for a moment after a change. It returns
// nil when ctx is done, and closes the watcher.
func (w *Watcher) Run(ctx context.Context, onChange func(names []string)) error {
	// TODO
	return nil
}
