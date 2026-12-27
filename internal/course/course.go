// Package course loads the curriculum: which chapters and exercises exist, in
// which order, and the hints and metadata that go with them.
package course

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"

	"github.com/BurntSushi/toml"
)

// Mode says how an exercise is checked.
type Mode string

const (
	ModeRun    Mode = "run"    // build the program, run it, compare what it prints
	ModeTest   Mode = "test"   // run the tests next to the exercise
	ModeMutate Mode = "mutate" // the learner writes tests; they must catch planted bugs
)

// Mutant is a planted bug: Old is replaced by New in File, and the learner's
// tests are expected to notice.
type Mutant struct {
	Desc string `toml:"desc"`
	File string `toml:"file"`
	Old  string `toml:"old"`
	New  string `toml:"new"`
}

// Exercise is one step of the course.
type Exercise struct {
	ID       string   `toml:"id"`
	Dir      string   `toml:"dir"`
	Title    string   `toml:"title"`
	Kind     string   `toml:"kind"`
	Mode     Mode     `toml:"mode"`
	Level    int      `toml:"level"`
	Race     bool     `toml:"race,omitempty"`
	Database bool     `toml:"database,omitempty"` // needs the Postgres from compose.yaml
	Edit     []string `toml:"edit"`
	Concepts []string `toml:"concepts"`
	Docs     []string `toml:"docs"`
	Hints    []string `toml:"hints,multiline"`
	Expect   string   `toml:"expect,multiline,omitempty"`
	Mutants  []Mutant `toml:"mutant,omitempty"`

	Chapter *Chapter `toml:"-"`
	Number  int      `toml:"-"` // 1-based position in the whole course
}

// Chapter groups exercises on one topic.
type Chapter struct {
	ID        string      `toml:"id"`
	Title     string      `toml:"title"`
	Part      string      `toml:"part"`
	Summary   string      `toml:"summary"`
	Exercises []*Exercise `toml:"exercise"`
}

// Course is the whole curriculum rooted at a clone of the repository.
type Course struct {
	Root     string
	Chapters []*Chapter
	All      []*Exercise
}

// ErrNoRoot means the current directory is not inside a golangling clone.
var ErrNoRoot = errors.New("this doesn't look like a golangling folder: run the command from inside your clone")

// FindRoot walks up from dir to the folder that holds the curriculum.
func FindRoot(dir string) (string, error) {
	dir, err := filepath.Abs(dir)
	if err != nil {
		return "", err
	}
	for {
		_, errC := os.Stat(filepath.Join(dir, "curriculum"))
		_, errE := os.Stat(filepath.Join(dir, "exercises"))
		if errC == nil && errE == nil {
			return dir, nil
		}
		parent := filepath.Dir(dir)
		if parent == dir {
			return "", ErrNoRoot
		}
		dir = parent
	}
}

// Load reads every curriculum/*.toml file, in file-name order.
func Load(root string) (*Course, error) {
	root, err := filepath.Abs(root)
	if err != nil {
		return nil, err
	}
	files, err := filepath.Glob(filepath.Join(root, "curriculum", "*.toml"))
	if err != nil {
		return nil, err
	}
	if len(files) == 0 {
		return nil, fmt.Errorf("no curriculum files found in %s", filepath.Join(root, "curriculum"))
	}
	slices.Sort(files)
	c := &Course{Root: root}
	seen := map[string]bool{}
	for _, f := range files {
		ch := &Chapter{}
		if _, err := toml.DecodeFile(f, ch); err != nil {
			return nil, fmt.Errorf("%s: %w", filepath.Base(f), err)
		}
		for _, ex := range ch.Exercises {
			if seen[ex.ID] {
				return nil, fmt.Errorf("%s: duplicate exercise id %q", filepath.Base(f), ex.ID)
			}
			seen[ex.ID] = true
			ex.Chapter = ch
			c.All = append(c.All, ex)
			ex.Number = len(c.All)
		}
		c.Chapters = append(c.Chapters, ch)
	}
	return c, nil
}

// RelDir is the exercise folder relative to the repository root, with slashes.
func (e *Exercise) RelDir() string { return "exercises/" + e.Chapter.ID + "/" + e.Dir }

// RelSolution is the matching solution folder.
func (e *Exercise) RelSolution() string { return "solutions/" + e.Chapter.ID + "/" + e.Dir }

// MainFile is the file the learner should open first, relative to the root.
func (e *Exercise) MainFile() string { return e.RelDir() + "/" + e.Edit[0] }

// Path turns a slash-separated path relative to the root into a real one.
func (c *Course) Path(rel string) string { return filepath.Join(c.Root, filepath.FromSlash(rel)) }

// Find resolves what a person typed: an id, a number, a file path, or an
// unambiguous part of an id.
func (c *Course) Find(q string) (*Exercise, error) {
	q = strings.TrimSpace(q)
	for _, e := range c.All {
		if strings.EqualFold(e.ID, q) || fmt.Sprint(e.Number) == q {
			return e, nil
		}
	}
	// A path may be relative to the current folder or to the course.
	for _, p := range []string{q, c.Path(q)} {
		abs, err := filepath.Abs(p)
		if err != nil {
			continue
		}
		for _, e := range c.All {
			for _, dir := range []string{c.Path(e.RelDir()), c.Path(e.RelSolution())} {
				if abs == dir || strings.HasPrefix(abs, dir+string(filepath.Separator)) {
					return e, nil
				}
			}
		}
	}
	var hits []*Exercise
	for _, e := range c.All {
		if strings.Contains(strings.ToLower(e.ID), strings.ToLower(q)) {
			hits = append(hits, e)
		}
	}
	switch len(hits) {
	case 1:
		return hits[0], nil
	case 0:
		return nil, fmt.Errorf("no exercise called %q (try: go run . list)", q)
	}
	var names []string
	for _, h := range hits {
		names = append(names, h.ID)
	}
	return nil, fmt.Errorf("%q matches several exercises: %s", q, strings.Join(names, ", "))
}
