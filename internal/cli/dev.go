package cli

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"sync"

	"github.com/Nitesh000/golangling/internal/check"
	"github.com/Nitesh000/golangling/internal/course"
	"github.com/Nitesh000/golangling/internal/site"
	"github.com/Nitesh000/golangling/internal/ui"
)

const devUsage = `usage: go run . dev <command>   (for people changing the course itself)

  snapshot          store the current exercises as the originals "reset" uses
  snapshot-check    fail if the originals are out of date
  site <dir> [url]  build the website
  verify [filter]   prove that every exercise starts unsolved and that every
                    solution passes`

func (a *app) dev(ctx context.Context, pos []string) error {
	if len(pos) == 0 {
		return errors.New(devUsage)
	}
	switch pos[0] {
	case "snapshot", "snapshot-check":
		only := pos[0] == "snapshot-check"
		stale, err := a.course.WriteSnapshots(only)
		if err != nil {
			return err
		}
		if changed, err := a.readmeTable(only); err != nil {
			return err
		} else if changed {
			stale = append(stale, "the table in README.md")
		}
		if only && len(stale) > 0 {
			return fmt.Errorf("out of date: %s; run: go run . dev snapshot", strings.Join(stale, ", "))
		}
		a.println("everything is up to date; rewrote", len(stale))
		return nil
	case "site":
		if len(pos) < 2 {
			return errors.New(devUsage)
		}
		base := "https://nitesh000.github.io/golangling"
		if len(pos) > 2 {
			base = pos[2]
		}
		return site.Build(a.course, pos[1], base)
	case "verify":
		filter := ""
		if len(pos) > 1 {
			filter = pos[1]
		}
		return a.verify(ctx, filter)
	}
	return errors.New(devUsage)
}

// readmeTable keeps the list of chapters in the README in step with the course.
func (a *app) readmeTable(checkOnly bool) (changed bool, err error) {
	const begin, end = "<!-- course:begin -->\n", "<!-- course:end -->"
	path := a.course.Path("README.md")
	data, err := os.ReadFile(path)
	if err != nil {
		return false, err
	}
	text := strings.ReplaceAll(string(data), "\r\n", "\n")
	before, rest, ok1 := strings.Cut(text, begin)
	_, after, ok2 := strings.Cut(rest, end)
	if !ok1 || !ok2 {
		return false, errors.New("README.md has lost its course:begin and course:end markers")
	}
	var b strings.Builder
	fmt.Fprintf(&b, "**%d exercises in %d chapters.**\n", len(a.course.All), len(a.course.Chapters))
	part := ""
	for i, ch := range a.course.Chapters {
		if ch.Part != part {
			part = ch.Part
			fmt.Fprintf(&b, "\n### %s\n\n| | Chapter | Exercises | You'll meet |\n|--:|---|--:|---|\n", part)
		}
		var topics []string
		for _, e := range ch.Exercises {
			topics = append(topics, e.Concepts[0])
		}
		fmt.Fprintf(&b, "| %d | [%s](exercises/%s) | %d | %s |\n", i+1, ch.Title, ch.ID, len(ch.Exercises), strings.Join(topics, ", "))
	}
	next := before + begin + b.String() + "\n" + end + after
	if next == text {
		return false, nil
	}
	if checkOnly {
		return true, nil
	}
	return true, os.WriteFile(path, []byte(next), 0o644)
}

func (a *app) verify(ctx context.Context, filter string) error {
	var list []*course.Exercise
	for _, e := range a.course.All {
		if strings.Contains(e.Chapter.ID+"/"+e.ID, filter) {
			list = append(list, e)
		}
	}
	problems := make([][]string, len(list))
	sem := make(chan struct{}, max(2, runtime.NumCPU()/2))
	var wg sync.WaitGroup
	for i, e := range list {
		wg.Go(func() {
			sem <- struct{}{}
			defer func() { <-sem }()
			problems[i] = a.verifyOne(ctx, e)
		})
	}
	wg.Wait()
	bad := 0
	for i, e := range list {
		if len(problems[i]) == 0 {
			continue
		}
		bad++
		a.println(ui.Bad.Render("✗ " + e.Chapter.ID + "/" + e.ID))
		for _, p := range problems[i] {
			a.println("    " + strings.ReplaceAll(strings.TrimSpace(p), "\n", "\n    "))
		}
	}
	if bad > 0 {
		return fmt.Errorf("%d of %d exercises have problems", bad, len(list))
	}
	a.println(ui.Good.Render("✓"), len(list), "exercises: all start unsolved, all solutions pass")
	return nil
}

func (a *app) verifyOne(ctx context.Context, e *course.Exercise) (problems []string) {
	add := func(format string, args ...any) { problems = append(problems, fmt.Sprintf(format, args...)) }
	if len(e.Hints) == 0 || len(e.Edit) == 0 || e.Level < 1 || e.Level > 5 {
		add("needs hints, a file to edit and a level from 1 to 5")
		return
	}
	if r := a.check.CheckSolution(ctx, e); !r.OK() {
		add("solution fails:\n%s", ui.Result(r, a.course.Root, 100))
	}
	switch r := a.check.CheckOriginal(ctx, e); {
	case r.OK():
		add("the untouched exercise already passes")
	case r.Status == check.Broken || r.Status == check.NoDatabase:
		add("the untouched exercise can't be checked:\n%s", r.Raw)
	}

	// Provided files must be the same on both sides, apart from import paths.
	editable := map[string]bool{}
	for _, f := range e.Edit {
		editable[f] = true
	}
	originals, err := a.course.Originals(e)
	if err != nil {
		add("%v", err)
		return
	}
	sol := a.course.Path(e.RelSolution())
	err = filepath.WalkDir(sol, func(p string, d fs.DirEntry, err error) error {
		if err != nil || d.IsDir() {
			return err
		}
		rel, _ := filepath.Rel(sol, p)
		rel = filepath.ToSlash(rel)
		if editable[rel] {
			return nil
		}
		data, err := os.ReadFile(p)
		if err != nil {
			return err
		}
		want := bytes.ReplaceAll(originals[rel], []byte("golangling/exercises/"), []byte("golangling/solutions/"))
		if !bytes.Equal(bytes.ReplaceAll(data, []byte("\r\n"), []byte("\n")), want) {
			add("solutions copy of %s differs from the exercise's", rel)
		}
		return nil
	})
	if err != nil {
		add("%v", err)
	}
	return
}
