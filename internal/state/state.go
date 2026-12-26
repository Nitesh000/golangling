// Package state remembers the learner's progress in .golangling/progress.json.
package state

import (
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"slices"
	"time"

	"github.com/Nitesh000/golangling/internal/course"
)

const dayFormat = "2006-01-02"

// Record is what we remember about one exercise.
type Record struct {
	SolvedAt time.Time `json:"solved_at,omitzero"`
	Attempts int       `json:"attempts,omitempty"`
	Hints    int       `json:"hints,omitempty"`  // hints revealed so far
	Peeked   bool      `json:"peeked,omitempty"` // looked at the solution before solving
	XP       int       `json:"xp,omitempty"`
}

// State is the whole progress file.
type State struct {
	Current string `json:"current,omitempty"`
	// Advanced is set when solving an exercise moved Current to the next one.
	Advanced bool               `json:"advanced,omitempty"`
	Records  map[string]*Record `json:"exercises"`
	Days     []string           `json:"days,omitempty"` // days with at least one solve, sorted

	path string
	now  func() time.Time
}

// Load reads the progress file, or starts a new one.
func Load(root string) (*State, error) {
	s := &State{path: filepath.Join(root, ".golangling", "progress.json"), now: time.Now}
	data, err := os.ReadFile(s.path)
	if err != nil && !errors.Is(err, fs.ErrNotExist) {
		return nil, err
	}
	if err == nil {
		if err := json.Unmarshal(data, s); err != nil {
			return nil, fmt.Errorf("your progress file %s is damaged (%w); fix it or delete it to start over", s.path, err)
		}
	}
	if s.Records == nil {
		s.Records = map[string]*Record{}
	}
	return s, nil
}

// Save writes atomically, so a crash can't corrupt anyone's progress.
func (s *State) Save() error {
	data, err := json.MarshalIndent(s, "", "  ")
	if err != nil {
		return err
	}
	if err := os.MkdirAll(filepath.Dir(s.path), 0o755); err != nil {
		return err
	}
	tmp := s.path + ".tmp"
	if err := os.WriteFile(tmp, data, 0o644); err != nil {
		return err
	}
	return os.Rename(tmp, s.path)
}

// Get returns the record of an exercise, creating it if needed.
func (s *State) Get(id string) *Record {
	r := s.Records[id]
	if r == nil {
		r = &Record{}
		s.Records[id] = r
	}
	return r
}

// Solved reports whether an exercise has ever passed.
func (s *State) Solved(id string) bool {
	r := s.Records[id]
	return r != nil && !r.SolvedAt.IsZero()
}

// Reward is what solving the exercise now would earn.
func (s *State) Reward(e *course.Exercise) int {
	xp := e.Level * 10
	if r := s.Records[e.ID]; r != nil {
		if r.Peeked {
			return xp / 2
		}
		xp = max(xp-2*r.Hints, xp/2)
	}
	return xp
}

// MarkSolved records the first pass and returns the XP earned (0 if it was
// solved before).
func (s *State) MarkSolved(e *course.Exercise) int {
	if s.Solved(e.ID) {
		return 0
	}
	r := s.Get(e.ID)
	r.XP = s.Reward(e)
	r.SolvedAt = s.now()
	if day := s.now().Format(dayFormat); !slices.Contains(s.Days, day) {
		s.Days = append(s.Days, day)
		slices.Sort(s.Days)
	}
	return r.XP
}

// CurrentExercise is the one being worked on, or the first unsolved one.
func (s *State) CurrentExercise(c *course.Course) *course.Exercise {
	for _, e := range c.All {
		if e.ID == s.Current {
			return e
		}
	}
	if e := s.NextUnsolved(c, nil); e != nil {
		return e
	}
	return c.All[0]
}

// NextUnsolved finds the next unsolved exercise after e, wrapping around to
// anything skipped earlier. It returns nil when everything is solved.
func (s *State) NextUnsolved(c *course.Course, e *course.Exercise) *course.Exercise {
	start := 0
	if e != nil {
		start = e.Number // Number is 1-based, so this is the one after e
	}
	for i := range c.All {
		cand := c.All[(start+i)%len(c.All)]
		if !s.Solved(cand.ID) {
			return cand
		}
	}
	return nil
}

// SolvedIn counts solved exercises in a list.
func (s *State) SolvedIn(list []*course.Exercise) int {
	n := 0
	for _, e := range list {
		if s.Solved(e.ID) {
			n++
		}
	}
	return n
}

// XP is the total earned.
func (s *State) XP() int {
	n := 0
	for _, r := range s.Records {
		n += r.XP
	}
	return n
}

// Streak counts consecutive active days ending today or yesterday.
func (s *State) Streak() int {
	day := s.now()
	if !slices.Contains(s.Days, day.Format(dayFormat)) {
		day = day.AddDate(0, 0, -1)
	}
	n := 0
	for slices.Contains(s.Days, day.Format(dayFormat)) {
		n++
		day = day.AddDate(0, 0, -1)
	}
	return n
}

var ranks = []struct {
	at   int // percent of the course solved
	name string
}{
	{0, "Curious Gopher"}, {8, "Tunnel Digger"}, {20, "Apprentice Gopher"}, {35, "Idiomatic Gopher"},
	{50, "Concurrent Gopher"}, {65, "Backend Gopher"}, {80, "Senior Gopher"}, {92, "Principal Gopher"}, {100, "Industry Expert"},
}

// Rank turns progress into a title.
func Rank(solved, total int) string {
	name := ranks[0].name
	for _, r := range ranks {
		if solved*100 >= r.at*total {
			name = r.name
		}
	}
	return name
}
