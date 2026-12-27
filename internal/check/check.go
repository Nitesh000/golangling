// Package check builds and runs an exercise and reports what happened in a
// structured form the user interfaces can display.
package check

import (
	"bufio"
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/Nitesh000/golangling/internal/course"
	"github.com/Nitesh000/golangling/internal/db"
	"github.com/Nitesh000/golangling/internal/explain"
)

// Status is the overall outcome.
type Status int

const (
	Pass       Status = iota
	Build             // did not compile, or go vet objected
	Failed            // ran, but tests failed or the program crashed
	Output            // ran, but printed the wrong thing
	Survived          // the learner's tests missed a planted bug
	NoTests           // a write-the-tests exercise without tests
	Broken            // the toolchain itself had a problem
	NoDatabase        // Postgres could not be started
)

// Problem is a message tied to a place in the code.
type Problem struct {
	File      string // relative to the repository root
	Line, Col int
	Msg       string
	Tip       *explain.Tip
}

// Test is one test or subtest.
type Test struct {
	Name    string
	Passed  bool
	Skipped bool
	Output  string
}

// Bug is the outcome of one planted bug.
type Bug struct {
	Desc   string
	Caught bool
}

// Result is everything there is to say about one check.
type Result struct {
	Exercise *course.Exercise
	Status   Status
	Duration time.Duration
	Problems []Problem
	Tests    []Test
	Bugs     []Bug
	Crash    string       // panic, race or timeout headline
	CrashAt  *Problem     // where in the learner's code it happened
	Tip      *explain.Tip // explanation of Crash
	Got      string       // program output (run mode)
	Notes    []string
	Raw      string
}

// OK reports whether the exercise is solved.
func (r *Result) OK() bool { return r.Status == Pass }

const (
	testTimeout = 20 * time.Second
	runTimeout  = 10 * time.Second
	// The first run of a chapter may download and compile large packages.
	toolTimeout = 10 * time.Minute
)

// Checker runs exercises of a course.
type Checker struct {
	Course *course.Course
}

// Check checks the learner's working copy.
func (c Checker) Check(ctx context.Context, e *course.Exercise) *Result {
	res := c.checkDir(ctx, e, e.RelDir(), nil)
	if changed := c.Course.ChangedTests(e); len(changed) > 0 {
		res.Notes = append(res.Notes, fmt.Sprintf("%s was changed. You only need to edit %s; `go run . reset %s` restores everything.",
			strings.Join(changed, ", "), strings.Join(e.Edit, ", "), e.ID))
	}
	return res
}

// CheckSolution checks the reference solution.
func (c Checker) CheckSolution(ctx context.Context, e *course.Exercise) *Result {
	return c.checkDir(ctx, e, e.RelSolution(), nil)
}

// CheckOriginal checks the untouched exercise, whatever the working copy says.
func (c Checker) CheckOriginal(ctx context.Context, e *course.Exercise) *Result {
	files, err := c.Course.Originals(e)
	if err != nil {
		return broken(e, err)
	}
	overlay := map[string][]byte{}
	for name, data := range files {
		overlay[e.RelDir()+"/"+name] = data
	}
	return c.checkDir(ctx, e, e.RelDir(), overlay)
}

func broken(e *course.Exercise, err error) *Result {
	return &Result{Exercise: e, Status: Broken, Raw: err.Error()}
}

func (c Checker) checkDir(ctx context.Context, e *course.Exercise, dir string, overlay map[string][]byte) *Result {
	start := time.Now()
	ctx, cancel := context.WithTimeout(ctx, toolTimeout)
	defer cancel()
	if e.Database {
		if err := db.Start(ctx, c.Course.Root); err != nil {
			return &Result{Exercise: e, Status: NoDatabase, Raw: err.Error(), Duration: time.Since(start)}
		}
	}
	tmp, err := os.MkdirTemp("", "golangling-")
	if err != nil {
		return broken(e, err)
	}
	defer os.RemoveAll(tmp)

	var res *Result
	switch e.Mode {
	case course.ModeRun:
		res = c.run(ctx, e, dir, overlay, tmp)
	case course.ModeMutate:
		res = c.mutate(ctx, e, dir, overlay, tmp)
	default:
		res = c.test(ctx, e, dir, overlay, tmp, e.Race)
	}
	res.Exercise = e
	res.Duration = time.Since(start)
	return res
}

// overlayArgs writes replacement files to tmp and returns the build flag that
// makes the go command see them instead of the real ones.
func (c Checker) overlayArgs(files map[string][]byte, tmp string) ([]string, error) {
	if len(files) == 0 {
		return nil, nil
	}
	dir, err := os.MkdirTemp(tmp, "overlay-")
	if err != nil {
		return nil, err
	}
	replace := map[string]string{}
	for rel, data := range files {
		p := filepath.Join(dir, strconv.Itoa(len(replace))+"-"+filepath.Base(rel))
		if err := os.WriteFile(p, data, 0o644); err != nil {
			return nil, err
		}
		replace[c.Course.Path(rel)] = p
	}
	data, err := json.Marshal(map[string]any{"Replace": replace})
	if err != nil {
		return nil, err
	}
	p := filepath.Join(dir, "overlay.json")
	return []string{"-overlay=" + p}, os.WriteFile(p, data, 0o644)
}

func (c Checker) goCmd(ctx context.Context, args ...string) (string, error) {
	cmd := exec.CommandContext(ctx, "go", args...)
	cmd.Dir = c.Course.Root
	cmd.WaitDelay = 2 * time.Second
	var buf bytes.Buffer
	cmd.Stdout, cmd.Stderr = &buf, &buf
	err := cmd.Run()
	return buf.String(), err
}

// --- run mode ---------------------------------------------------------------

func (c Checker) run(ctx context.Context, e *course.Exercise, dir string, overlay map[string][]byte, tmp string) *Result {
	ov, err := c.overlayArgs(overlay, tmp)
	if err != nil {
		return broken(e, err)
	}
	bin := filepath.Join(tmp, "program.exe")
	out, err := c.goCmd(ctx, append(append([]string{"build", "-o", bin}, ov...), "./"+dir)...)
	if err != nil {
		return c.buildResult(out)
	}
	// "go build" skips vet, which catches mistakes like a wrong Printf verb.
	if out, err := c.goCmd(ctx, append(append([]string{"vet"}, ov...), "./"+dir)...); err != nil {
		return c.buildResult(out)
	}
	ctx, cancel := context.WithTimeout(ctx, runTimeout)
	defer cancel()
	cmd := exec.CommandContext(ctx, bin)
	cmd.Dir = c.Course.Path(dir)
	cmd.WaitDelay = time.Second
	var stdout, both limited
	cmd.Stdout = writers{&stdout, &both}
	cmd.Stderr = &both
	err = cmd.Run()
	res := &Result{Got: stdout.String(), Raw: both.String()}
	if ctx.Err() != nil {
		res.Status = Failed
		res.Crash = "The program took too long and was stopped"
		c.explainCrash(res, "took too long")
		return res
	}
	if err != nil {
		res.Status = Failed
		res.Crash = headline(both.String())
		if res.Crash == "" {
			res.Crash = err.Error()
		}
		c.explainCrash(res, both.String())
		return res
	}
	if clean(res.Got) != clean(e.Expect) {
		res.Status = Output
	}
	return res
}

type writers []*limited

func (w writers) Write(p []byte) (int, error) {
	for _, x := range w {
		x.Write(p)
	}
	return len(p), nil
}

// limited is a buffer that stops growing, for programs that print forever.
type limited struct {
	mu  sync.Mutex
	buf bytes.Buffer
}

func (l *limited) Write(p []byte) (int, error) {
	l.mu.Lock()
	defer l.mu.Unlock()
	if room := 64<<10 - l.buf.Len(); room > 0 {
		l.buf.Write(p[:min(room, len(p))])
	}
	return len(p), nil
}

func (l *limited) String() string {
	l.mu.Lock()
	defer l.mu.Unlock()
	return l.buf.String()
}

// clean ignores trailing spaces and blank lines at the end.
func clean(s string) string {
	lines := strings.Split(strings.ReplaceAll(s, "\r\n", "\n"), "\n")
	for i := range lines {
		lines[i] = strings.TrimRight(lines[i], " \t")
	}
	return strings.TrimRight(strings.Join(lines, "\n"), "\n")
}

// --- test mode --------------------------------------------------------------

type event struct {
	Action string
	Test   string
	Output string
}

func (c Checker) test(ctx context.Context, e *course.Exercise, dir string, overlay map[string][]byte, tmp string, race bool) *Result {
	ov, err := c.overlayArgs(overlay, tmp)
	if err != nil {
		return broken(e, err)
	}
	args := []string{"test", "-json", "-count=1", "-timeout=" + testTimeout.String()}
	if race {
		args = append(args, "-race")
	}
	out, err := c.goCmd(ctx, append(append(args, ov...), "./"+dir)...)
	if race && err != nil && raceUnavailable(out) {
		res := c.test(ctx, e, dir, overlay, tmp, false)
		res.Notes = append(res.Notes, "Checked without the race detector, because it needs a C compiler (gcc or clang) on this machine.")
		return res
	}

	res := &Result{}
	var plain, build strings.Builder
	order := []string{}
	outputs := map[string]*strings.Builder{}
	status := map[string]string{}
	sc := bufio.NewScanner(strings.NewReader(out))
	sc.Buffer(nil, 4<<20)
	for sc.Scan() {
		line := sc.Text()
		var ev event
		if !strings.HasPrefix(line, "{") || json.Unmarshal([]byte(line), &ev) != nil {
			plain.WriteString(line + "\n")
			build.WriteString(line + "\n")
			continue
		}
		plain.WriteString(ev.Output)
		switch ev.Action {
		case "build-output":
			build.WriteString(ev.Output)
		case "run":
			order = append(order, ev.Test)
			outputs[ev.Test] = &strings.Builder{}
		case "output":
			if b := outputs[ev.Test]; b != nil {
				b.WriteString(ev.Output)
			}
		case "pass", "fail", "skip":
			if ev.Test != "" {
				status[ev.Test] = ev.Action
			}
		}
	}
	res.Raw = plain.String()
	if err != nil && len(order) == 0 {
		b := c.buildResult(build.String() + res.Raw)
		b.Raw = res.Raw
		if len(b.Problems) == 0 {
			// Crashed before any test ran, for example in init().
			if h := headline(res.Raw); h != "" {
				b.Status, b.Crash = Failed, h
				c.explainCrash(b, res.Raw)
			}
		}
		return b
	}

	hasChild := map[string]bool{}
	for _, name := range order {
		if i := strings.LastIndex(name, "/"); i > 0 {
			hasChild[name[:i]] = true
		}
	}
	for _, name := range order {
		text := testOutput(outputs[name].String())
		if hasChild[name] && (status[name] == "pass" || text == "") {
			continue // its subtests already tell the story
		}
		res.Tests = append(res.Tests, Test{
			Name:    name,
			Passed:  status[name] == "pass" || status[name] == "skip",
			Skipped: status[name] == "skip",
			Output:  text,
		})
	}
	if err != nil {
		res.Status = Failed
		if res.Crash = headline(res.Raw); res.Crash != "" {
			c.explainCrash(res, res.Raw)
		}
	}
	return res
}

func raceUnavailable(out string) bool {
	return strings.Contains(out, "-race requires cgo") || strings.Contains(out, "-race is not supported") ||
		strings.Contains(out, "C compiler") || strings.Contains(out, "cgo: ")
}

// testOutput keeps what the test had to say and drops framework noise.
func testOutput(s string) string {
	var keep []string
	trace := false
	for _, line := range strings.Split(s, "\n") {
		t := strings.TrimSpace(line)
		// testify repeats the test's name and prints full paths.
		if strings.HasPrefix(t, "Error Trace:") {
			trace = true
		} else if strings.HasPrefix(t, "Error:") {
			trace = false
		}
		if trace || strings.HasPrefix(t, "Test:") {
			continue
		}
		if strings.HasPrefix(t, "=== ") || strings.HasPrefix(t, "--- ") {
			continue
		}
		// Stack traces are summarised separately.
		if strings.HasPrefix(t, "panic: ") || strings.HasPrefix(t, "fatal error: ") ||
			strings.HasPrefix(t, "WARNING: DATA RACE") || strings.HasPrefix(t, "==========") {
			break
		}
		keep = append(keep, strings.TrimPrefix(line, "    "))
	}
	return strings.Trim(strings.Join(keep, "\n"), "\n")
}

// --- mutate mode ------------------------------------------------------------

func (c Checker) mutate(ctx context.Context, e *course.Exercise, dir string, overlay map[string][]byte, tmp string) *Result {
	res := c.test(ctx, e, dir, overlay, tmp, false)
	if res.Status != Pass {
		return res
	}
	if len(res.Tests) == 0 {
		res.Status = NoTests
		return res
	}
	res.Bugs = make([]Bug, len(e.Mutants))
	var wg sync.WaitGroup
	errs := make([]error, len(e.Mutants))
	for i, m := range e.Mutants {
		wg.Go(func() {
			rel := dir + "/" + m.File
			src, ok := overlay[rel]
			if !ok {
				var err error
				if src, err = os.ReadFile(c.Course.Path(rel)); err != nil {
					errs[i] = err
					return
				}
			}
			if !bytes.Contains(src, []byte(m.Old)) {
				errs[i] = fmt.Errorf("%s was changed, so the planted bug %q can't be applied. Run `go run . reset %s`", m.File, m.Desc, e.ID)
				return
			}
			files := map[string][]byte{rel: bytes.Replace(src, []byte(m.Old), []byte(m.New), 1)}
			for k, v := range overlay {
				if k != rel {
					files[k] = v
				}
			}
			mr := c.test(ctx, e, dir, files, tmp, false)
			if mr.Status == Build || mr.Status == Broken {
				errs[i] = fmt.Errorf("planted bug %q does not build:\n%s", m.Desc, mr.Raw)
			}
			res.Bugs[i] = Bug{Desc: m.Desc, Caught: mr.Status == Failed}
		})
	}
	wg.Wait()
	if err := errors.Join(errs...); err != nil {
		return broken(e, err)
	}
	for _, b := range res.Bugs {
		if !b.Caught {
			res.Status = Survived
		}
	}
	return res
}

// --- reading toolchain output -----------------------------------------------

// importProblem matches import errors that come without a position.
var importProblem = regexp.MustCompile(`imports [^\n]*import cycle not allowed`)

var position = regexp.MustCompile(`^(?:vet: )?((?:[A-Za-z]:)?[^:\s][^:]*\.go):(\d+):(?:(\d+):)? (.+)$`)

func (c Checker) buildResult(out string) *Result {
	res := &Result{Status: Build, Raw: out}
	seen := map[string]bool{}
	lines := strings.Split(strings.ReplaceAll(out, "\r\n", "\n"), "\n")
	for i, line := range lines {
		m := position.FindStringSubmatch(line)
		if m == nil {
			continue
		}
		p := Problem{File: c.rel(m[1]), Msg: m[4]}
		p.Line, _ = strconv.Atoi(m[2])
		p.Col, _ = strconv.Atoi(m[3])
		// The compiler continues some messages on tab-indented lines.
		for _, next := range lines[i+1:] {
			if !strings.HasPrefix(next, "\t") {
				break
			}
			p.Msg += "\n" + strings.TrimRight(next, " ")
		}
		// One mistake often triggers several messages for the same line; the
		// first is the useful one.
		if key := fmt.Sprint(p.File, ":", p.Line); seen[key] {
			continue
		} else {
			seen[key] = true
		}
		if tip, ok := explain.Compile(p.Msg); ok {
			p.Tip = &tip
		}
		res.Problems = append(res.Problems, p)
	}
	if len(res.Problems) == 0 {
		if m := importProblem.FindStringSubmatch(out); m != nil {
			p := Problem{Msg: m[0]}
			if tip, ok := explain.Compile(m[0]); ok {
				p.Tip = &tip
			}
			res.Problems = append(res.Problems, p)
			return res
		}
		res.Status = Broken
	}
	return res
}

// rel shortens a path from the toolchain to one relative to the root.
func (c Checker) rel(p string) string {
	if !filepath.IsAbs(p) {
		p = filepath.Join(c.Course.Root, p)
	}
	if r, err := filepath.Rel(c.Course.Root, p); err == nil {
		p = r
	}
	return filepath.ToSlash(p)
}

var crashLine = regexp.MustCompile(`(?m)^\s*(panic: .+|fatal error: .+|WARNING: DATA RACE)$`)

func headline(out string) string {
	m := crashLine.FindStringSubmatch(out)
	if m == nil {
		return ""
	}
	h := strings.TrimSpace(m[1])
	h = strings.TrimSuffix(h, " [recovered, repanicked]")
	h = strings.TrimSuffix(h, " [recovered]")
	return h
}

var frame = regexp.MustCompile(`(?m)^\s+(\S.*\.go):(\d+)(?: \+0x[0-9a-f]+)?\s*$`)

func (c Checker) explainCrash(res *Result, out string) {
	if tip, ok := explain.Runtime(out); ok {
		res.Tip = &tip
	}
	for _, m := range frame.FindAllStringSubmatch(out, -1) {
		rel := c.rel(m[1])
		if strings.HasPrefix(rel, "exercises/") && !strings.HasSuffix(rel, "_test.go") {
			line, _ := strconv.Atoi(m[2])
			res.CrashAt = &Problem{File: rel, Line: line}
			return
		}
	}
}
