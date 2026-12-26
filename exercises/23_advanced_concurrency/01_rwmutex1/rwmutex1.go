// rwmutex1: Many readers, one writer
//
// Settings are read all the time and hardly ever changed. With a plain Mutex the
// readers would wait for each other for no reason. An RWMutex lets all readers
// in at once, but writers only alone.
//
// It is a bit slower than a Mutex, so it pays off only if reading takes some
// time and happens often.
//
// YOUR TASK: make Settings safe for concurrent use.
//
// Check it:  go run . check rwmutex1
// Stuck?     go run . hint rwmutex1

package rwmutex1

type Settings struct {
	// TODO
	m map[string]int
}

func New() *Settings { return &Settings{m: map[string]int{}} }

func (s *Settings) Get(key string) int {
	return s.m[key]
}

// All returns all settings. Changing the result doesn't change the settings.
func (s *Settings) All() map[string]int {
	return s.m
}

// Update replaces a value by change(old value). No other update gets in
// between.
func (s *Settings) Update(key string, change func(old int) int) {
	s.m[key] = change(s.m[key])
}

// Read calls f with the value. Several of these can run at the same time.
func (s *Settings) Read(key string, f func(int)) {
	f(s.m[key])
}
