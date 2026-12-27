// Package cli implements the golangling commands.
package cli

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"io"
	"os"
	"os/exec"
	"os/signal"
	"runtime"
	"slices"
	"strings"

	"github.com/charmbracelet/lipgloss"
	"github.com/charmbracelet/x/term"

	"github.com/Nitesh000/golangling/internal/check"
	"github.com/Nitesh000/golangling/internal/course"
	"github.com/Nitesh000/golangling/internal/db"
	"github.com/Nitesh000/golangling/internal/editor"
	"github.com/Nitesh000/golangling/internal/state"
	"github.com/Nitesh000/golangling/internal/tui"
	"github.com/Nitesh000/golangling/internal/ui"
)

const usage = `golangling: learn Go by doing, in your own editor

  go run .                    open the dashboard (re-checks whenever you save)
  go run . check [exercise]   check one exercise, by default the current one
  go run . hint [exercise]    reveal the next hint
  go run . solution <exercise>   show the reference solution
  go run . next               go to the next unsolved exercise
  go run . goto <exercise>    make an exercise the current one
  go run . open [exercise]    open the exercise in your editor
  go run . list [chapter]     the whole course with your progress
  go run . stats              progress per chapter
  go run . reset <exercise>   start an exercise over (your version is backed up)
  go run . doctor             check that your setup works
  go run . db start|stop      the Postgres for the database chapters (needs Docker)

An exercise can be given by name (slices1), number (23) or path
(exercises/04_collections/02_slices). Part of a name is enough.

Flags: check --raw   show the untouched output of the go command
       check --all   check everything you have solved so far
       hint --all    reveal all hints

Tired of typing? "go install ." gives you a golangling command.
`

type app struct {
	course *course.Course
	state  *state.State
	check  check.Checker
	out    io.Writer
	width  int
}

var errFailed = errors.New("") // already reported, only the exit code matters

// Main runs a command and returns the exit code.
func Main(args []string) int {
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt)
	defer stop()
	err := run(ctx, args)
	if err == nil {
		return 0
	}
	if err != errFailed {
		fmt.Fprintln(os.Stderr, ui.Bad.Render("error: ")+err.Error())
	}
	return 1
}

func run(ctx context.Context, args []string) error {
	name := ""
	if len(args) > 0 {
		name, args = args[0], args[1:]
	}
	if slices.Contains([]string{"help", "-h", "--help", "-help"}, name) {
		fmt.Println(ui.Banner())
		fmt.Println()
		fmt.Print(usage)
		return nil
	}
	wd, err := os.Getwd()
	if err != nil {
		return err
	}
	root, err := course.FindRoot(wd)
	if err != nil {
		return err
	}
	c, err := course.Load(root)
	if err != nil {
		return err
	}
	s, err := state.Load(root)
	if err != nil {
		return err
	}
	a := &app{course: c, state: s, check: check.Checker{Course: c}, out: os.Stdout, width: 90}
	if w, _, err := term.GetSize(os.Stdout.Fd()); err == nil && w > 0 {
		a.width = min(w, 100)
	}

	fs := flag.NewFlagSet(name, flag.ContinueOnError)
	fs.Usage = func() { fmt.Fprint(os.Stderr, usage) }
	raw := fs.Bool("raw", false, "")
	all := fs.Bool("all", false, "")
	// Allow flags after the exercise name too.
	var pos []string
	for rest := args; ; {
		if err := fs.Parse(rest); err != nil {
			if errors.Is(err, flag.ErrHelp) {
				return nil
			}
			return errFailed
		}
		if fs.NArg() == 0 {
			break
		}
		pos, rest = append(pos, fs.Arg(0)), fs.Args()[1:]
	}

	switch name {
	case "", "watch", "tui":
		if !term.IsTerminal(os.Stdin.Fd()) || !term.IsTerminal(os.Stdout.Fd()) {
			return errors.New("the dashboard needs an interactive terminal; try `go run . check` or `go run . help`")
		}
		if len(pos) > 0 {
			e, err := c.Find(pos[0])
			if err != nil {
				return err
			}
			s.Current = e.ID
		}
		return tui.Run(c, s, name == "watch" || len(pos) > 0)
	case "check", "run", "test":
		if *all {
			return a.checkSolved(ctx)
		}
		return a.checkOne(ctx, pos, *raw)
	case "hint", "hints":
		return a.hint(pos, *all)
	case "solution":
		return a.solution(pos)
	case "next":
		return a.next()
	case "goto", "start":
		if len(pos) == 0 {
			return errors.New("which exercise? For example: go run . goto slices1")
		}
		e, err := c.Find(pos[0])
		if err != nil {
			return err
		}
		return a.show(e)
	case "open", "edit":
		return a.open(pos)
	case "list", "ls":
		return a.list(pos)
	case "stats", "progress":
		a.stats()
		return nil
	case "reset":
		return a.reset(pos)
	case "doctor":
		return a.doctor(ctx)
	case "db":
		return a.db(ctx, pos)
	case "dev":
		return a.dev(ctx, pos)
	}
	return fmt.Errorf("unknown command %q\n\n%s", name, usage)
}

func (a *app) println(s ...any) { fmt.Fprintln(a.out, s...) }

func (a *app) pick(pos []string) (*course.Exercise, error) {
	if len(pos) == 0 {
		return a.state.CurrentExercise(a.course), nil
	}
	return a.course.Find(pos[0])
}

func (a *app) checkOne(ctx context.Context, pos []string, raw bool) error {
	e, err := a.pick(pos)
	if err != nil {
		return err
	}
	a.println(ui.Header(e, len(a.course.All)))
	a.println(ui.Accent.Render(e.MainFile()))
	a.println()
	if e.Database && !db.Own() && !db.Running() {
		a.println(ui.Dim.Render(startingDB))
		a.println()
	}
	r := a.check.Check(ctx, e)
	if ctx.Err() != nil {
		return errors.New("stopped")
	}
	a.state.Current, a.state.Advanced = e.ID, false
	if !r.OK() && r.Status != check.NoDatabase {
		if !a.state.Solved(e.ID) {
			a.state.Get(e.ID).Attempts++
		}
	}
	if raw {
		a.println(strings.TrimSpace(r.Raw))
		a.println()
	}
	a.println(ui.Result(r, a.course.Root, a.width))
	a.println()
	if r.Status == check.NoDatabase {
		return errFailed
	}
	if !r.OK() {
		a.println(ui.Dim.Render("Stuck? go run . hint " + e.ID))
		if err := a.state.Save(); err != nil {
			return err
		}
		return errFailed
	}
	a.solved(e)
	return a.state.Save()
}

// solved records a pass and points to what comes next.
func (a *app) solved(e *course.Exercise) {
	if xp := a.state.MarkSolved(e); xp > 0 {
		a.println(ui.Warn.Render(fmt.Sprintf("+%d XP", xp)) + "   " + ui.Stats(a.course, a.state))
	}
	a.println(ui.Dim.Render("Compare with ours: go run . solution " + e.ID))
	next := a.state.NextUnsolved(a.course, e)
	if next == nil {
		a.println(ui.Good.Bold(true).Render("\nThat was the last one. You finished the whole course!"))
		return
	}
	a.state.Current, a.state.Advanced = next.ID, true
	a.println("Next up: " + ui.Bold.Render(next.Title) + "  " + ui.Accent.Render(next.MainFile()))
}

func (a *app) checkSolved(ctx context.Context) error {
	bad := 0
	for _, e := range a.course.All {
		if !a.state.Solved(e.ID) {
			continue
		}
		r := a.check.Check(ctx, e)
		if ctx.Err() != nil {
			return errors.New("stopped")
		}
		mark := ui.Good.Render("✓")
		if !r.OK() {
			mark = ui.Bad.Render("✗")
			bad++
		}
		a.println(mark, e.ID, ui.Dim.Render(e.Title))
	}
	if bad > 0 {
		return fmt.Errorf("%d solved exercises no longer pass", bad)
	}
	a.println("Everything you solved still passes.")
	return nil
}

func (a *app) hint(pos []string, all bool) error {
	e, err := a.pick(pos)
	if err != nil {
		return err
	}
	rec := a.state.Get(e.ID)
	switch {
	case all:
		rec.Hints = len(e.Hints)
	case rec.Hints < len(e.Hints):
		rec.Hints++
	}
	a.println(ui.Header(e, len(a.course.All)))
	a.println()
	a.println(ui.Hints(e, rec.Hints, a.width))
	if left := len(e.Hints) - rec.Hints; left > 0 {
		a.println("\n" + ui.Dim.Render(fmt.Sprintf("%d more. Run the command again for the next one.", left)))
	} else {
		a.println("\n" + ui.Dim.Render("That was the last hint. If you are still stuck: go run . solution "+e.ID))
	}
	return a.state.Save()
}

func (a *app) solution(pos []string) error {
	e, err := a.pick(pos)
	if err != nil {
		return err
	}
	text, err := ui.Solution(a.course, e)
	if err != nil {
		return err
	}
	a.println(text)
	if !a.state.Solved(e.ID) {
		a.state.Get(e.ID).Peeked = true
		a.println("\n" + ui.Dim.Render("Now close it and write it from memory. That is where the learning happens."))
	}
	return a.state.Save()
}

func (a *app) next() error {
	cur := a.state.CurrentExercise(a.course)
	if a.state.Advanced && !a.state.Solved(cur.ID) {
		return a.show(cur) // "check" already moved on; don't skip one
	}
	e := a.state.NextUnsolved(a.course, cur)
	if e == nil {
		a.println("Nothing left: you solved everything!")
		return nil
	}
	return a.show(e)
}

func (a *app) show(e *course.Exercise) error {
	a.state.Current, a.state.Advanced = e.ID, false
	a.println(ui.Header(e, len(a.course.All)))
	a.println("\nOpen  " + ui.Accent.Render(e.MainFile()))
	a.println("Then  go run . check")
	return a.state.Save()
}

func (a *app) open(pos []string) error {
	e, err := a.pick(pos)
	if err != nil {
		return err
	}
	cmd, takesOver := editor.Command(a.course.Path(e.MainFile()))
	if cmd == nil {
		return fmt.Errorf("I don't know your editor. Set GOLANGLING_EDITOR (for example to \"code\"), or open %s yourself", e.MainFile())
	}
	if err := a.show(e); err != nil {
		return err
	}
	if takesOver {
		cmd.Stdin, cmd.Stdout, cmd.Stderr = os.Stdin, os.Stdout, os.Stderr
	}
	return cmd.Run()
}

const startingDB = "Starting Postgres in Docker. The first time it is downloaded (about 125 MB)…"

func (a *app) db(ctx context.Context, pos []string) error {
	what := ""
	if len(pos) > 0 {
		what = pos[0]
	}
	switch {
	case what != "start" && what != "stop":
		return errors.New("usage: go run . db start, or go run . db stop")
	case db.Own():
		return errors.New("GOLANGLING_DB is set, so golangling uses your own Postgres and leaves it alone")
	case what == "stop":
		if err := db.Stop(ctx, a.course.Root); err != nil {
			return err
		}
		a.println(ui.Good.Render("✓"), "Postgres is stopped. The next database exercise starts it again.")
		return nil
	}
	if !db.Running() {
		a.println(ui.Dim.Render(startingDB))
	}
	if err := db.Start(ctx, a.course.Root); err != nil {
		return err
	}
	a.println(ui.Good.Render("✓"), "Postgres is ready: "+db.URL())
	return nil
}

func (a *app) list(pos []string) error {
	cur := a.state.CurrentExercise(a.course)
	shown := 0
	for _, ch := range a.course.Chapters {
		if len(pos) > 0 && !strings.Contains(strings.ToLower(ch.ID+" "+ch.Title), strings.ToLower(pos[0])) {
			continue
		}
		shown++
		a.println(fmt.Sprintf("\n%s  %s", ui.Title.Render(ch.Title), ui.Dim.Render(fmt.Sprintf("%d/%d", a.state.SolvedIn(ch.Exercises), len(ch.Exercises)))))
		for _, e := range ch.Exercises {
			a.println(fmt.Sprintf("  %s %3d  %-18s %s", ui.Mark(a.course, a.state, e, cur), e.Number, e.ID, ui.Dim.Render(e.Title)))
		}
	}
	if shown == 0 {
		return fmt.Errorf("no chapter matches %q", pos[0])
	}
	return nil
}

func (a *app) stats() {
	a.println(ui.Stats(a.course, a.state))
	part := ""
	for _, ch := range a.course.Chapters {
		if ch.Part != part {
			part = ch.Part
			a.println("\n" + ui.Bold.Render(part))
		}
		done := a.state.SolvedIn(ch.Exercises)
		a.println(fmt.Sprintf("  %-26s %s %d/%d", ch.Title, ui.Bar(done, len(ch.Exercises), 20), done, len(ch.Exercises)))
	}
}

func (a *app) reset(pos []string) error {
	if len(pos) == 0 {
		return errors.New("which exercise? For example: go run . reset slices1")
	}
	e, err := a.course.Find(pos[0])
	if err != nil {
		return err
	}
	touched := a.course.Touched(e)
	backup, err := a.course.Reset(e)
	if err != nil {
		return err
	}
	delete(a.state.Records, e.ID)
	a.state.Current = e.ID
	a.println(ui.Good.Render("✓"), e.ID, "is back to its starting point.")
	if touched {
		a.println(ui.Dim.Render("  Your version is saved in " + backup))
	}
	return a.state.Save()
}

func (a *app) doctor(ctx context.Context) error {
	ok := true
	report := func(good bool, what, help string) {
		if good {
			a.println(ui.Good.Render("✓"), what)
			return
		}
		a.println(ui.Warn.Render("!"), what)
		a.println("   " + ui.Prose(help, a.width-3))
	}
	out, err := exec.CommandContext(ctx, "go", "version").Output()
	if err != nil {
		ok = false
	}
	report(err == nil, "Go toolchain: "+strings.TrimSpace(string(out)), "Install Go from https://go.dev/dl")
	report(true, fmt.Sprintf("Course: %d exercises in %d chapters", len(a.course.All), len(a.course.Chapters)), "")

	race := a.course.All[0]
	for _, e := range a.course.All {
		if e.Race {
			race = e
			break
		}
	}
	r := a.check.CheckSolution(ctx, race)
	if !r.OK() {
		ok = false
	}
	report(r.OK(), "Building and testing works", "Checking a known-good solution failed:\n"+r.Raw)
	report(len(r.Notes) == 0, "Race detector", "Optional. The concurrency chapter is better with it, but it needs a C compiler ("+cHelp()+").")

	docker := exec.CommandContext(ctx, "docker", "compose", "version").Run() == nil && exec.CommandContext(ctx, "docker", "info").Run() == nil
	report(docker || db.Own(), "Docker", "Not needed until the database chapters. They use Postgres in Docker: https://docs.docker.com/get-started/get-docker/")

	cmd, _ := editor.Command("x")
	name := "none found"
	if cmd != nil {
		name = cmd.Args[0]
	}
	report(cmd != nil, "Editor: "+name, "Optional. Set `GOLANGLING_EDITOR` (for example to `code`) so the dashboard can open files for you.")
	out, err = exec.CommandContext(ctx, "go", "mod", "download").CombinedOutput()
	report(err == nil, "Packages for all chapters are downloaded, so you can work offline", "Couldn't download packages: "+strings.TrimSpace(string(out)))
	if !ok {
		return errFailed
	}
	a.println("\nYou're ready. Start with: " + lipgloss.NewStyle().Bold(true).Render("go run ."))
	return nil
}

func cHelp() string {
	switch runtime.GOOS {
	case "darwin":
		return "xcode-select --install"
	case "windows":
		return "for example MSYS2 with mingw-w64 gcc"
	}
	return "for example apt install gcc"
}
