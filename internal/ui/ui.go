// Package ui renders results, hints and lists. The plain commands and the
// interactive dashboard share it, so both look the same.
package ui

import (
	"fmt"
	"os"
	"strings"
	"time"

	"github.com/charmbracelet/lipgloss"
	"github.com/charmbracelet/x/ansi"

	"github.com/Nitesh000/golangling/internal/check"
	"github.com/Nitesh000/golangling/internal/course"
	"github.com/Nitesh000/golangling/internal/explain"
	"github.com/Nitesh000/golangling/internal/state"
)

var (
	cyan   = lipgloss.AdaptiveColor{Light: "#007d9c", Dark: "#5dc9e2"}
	pink   = lipgloss.AdaptiveColor{Light: "#b0185f", Dark: "#f78fb3"}
	green  = lipgloss.AdaptiveColor{Light: "#1a7f37", Dark: "#7ee787"}
	red    = lipgloss.AdaptiveColor{Light: "#cf222e", Dark: "#ff7b72"}
	yellow = lipgloss.AdaptiveColor{Light: "#8a5a00", Dark: "#f2cc60"}
	gray   = lipgloss.AdaptiveColor{Light: "#6e7781", Dark: "#8b949e"}

	Accent = lipgloss.NewStyle().Foreground(cyan)
	Title  = lipgloss.NewStyle().Foreground(cyan).Bold(true)
	Bold   = lipgloss.NewStyle().Bold(true)
	Good   = lipgloss.NewStyle().Foreground(green)
	Bad    = lipgloss.NewStyle().Foreground(red)
	Warn   = lipgloss.NewStyle().Foreground(yellow)
	Dim    = lipgloss.NewStyle().Foreground(gray)
	Code   = lipgloss.NewStyle().Foreground(pink)

	Box = lipgloss.NewStyle().Border(lipgloss.RoundedBorder()).BorderForeground(gray).Padding(0, 1)
)

// Prose wraps text to width and highlights `code`.
func Prose(s string, width int) string {
	width = max(width, 20)
	var out strings.Builder
	for i, part := range strings.Split(lipgloss.NewStyle().Width(width).Render(s), "`") {
		if i%2 == 1 {
			// Line by line, or lipgloss pads all of them to the same width.
			lines := strings.Split(part, "\n")
			for j, l := range lines {
				if j < len(lines)-1 {
					l = strings.TrimRight(l, " ")
				}
				lines[j] = Code.Render(l)
			}
			out.WriteString(strings.Join(lines, "\n"))
		} else {
			out.WriteString(part)
		}
	}
	return trimRight(out.String())
}

// hardWrap breaks lines that are too long and indents what follows.
// Tabs become spaces, because their width depends on where they start.
func hardWrap(s string, width int) string {
	var out []string
	for _, l := range strings.Split(strings.ReplaceAll(s, "\t", "  "), "\n") {
		pad := l[:len(l)-len(strings.TrimLeft(l, " "))]
		if len(pad) > width/2 {
			pad = ""
		}
		wrapped := ansi.Wrap(strings.TrimPrefix(l, pad), max(width-len(pad), 20), "")
		out = append(out, pad+strings.ReplaceAll(wrapped, "\n", "\n"+pad))
	}
	return strings.Join(out, "\n")
}

func trimRight(s string) string {
	lines := strings.Split(s, "\n")
	for i := range lines {
		lines[i] = strings.TrimRight(lines[i], " ")
	}
	return strings.Join(lines, "\n")
}

func indent(s, pad string) string { return pad + strings.ReplaceAll(s, "\n", "\n"+pad) }

// Bar draws a progress bar.
func Bar(done, total, width int) string {
	n := 0
	if total > 0 {
		n = done * width / total
		if done > 0 && n == 0 {
			n = 1
		}
	}
	return Good.Render(strings.Repeat("█", n)) + Dim.Render(strings.Repeat("░", width-n))
}

// Level draws the difficulty.
func Level(n int) string {
	return Warn.Render(strings.Repeat("★", n)) + Dim.Render(strings.Repeat("☆", max(0, 5-n)))
}

var kindIcon = map[string]string{
	"fix": "🔧", "complete": "📝", "predict": "🔮", "debug": "🐛", "write-tests": "🧪",
	"optimize": "⚡", "refactor": "🧹", "project": "🏆",
}

// Kind names the type of exercise.
func Kind(k string) string { return strings.TrimSpace(kindIcon[k]) + " " + k }

// Header introduces an exercise.
func Header(e *course.Exercise, total int) string {
	return fmt.Sprintf("%s  %s\n%s",
		Title.Render(e.Title), Dim.Render(fmt.Sprintf("%s · %d/%d · %s", e.ID, e.Number, total, e.Chapter.Title)),
		Kind(e.Kind)+"  "+Level(e.Level)+"  "+Dim.Render(strings.Join(e.Concepts, ", ")))
}

// Result renders the outcome of a check. Only the first few compiler messages
// are shown, because fixing the first often fixes the rest.
func Result(r *check.Result, root string, width int) string {
	var b strings.Builder
	line := func(format string, a ...any) { fmt.Fprintf(&b, format+"\n", a...) }
	took := Dim.Render("  " + r.Duration.Round(10*time.Millisecond).String())

	switch r.Status {
	case check.Pass:
		line("%s%s", Good.Bold(true).Render("✓ Solved!"), took)
	case check.Build:
		n := len(r.Problems)
		line("%s%s", Bad.Bold(true).Render(fmt.Sprintf("✗ Doesn't build yet: %d %s to fix", n, plural(n, "problem"))), took)
	case check.Failed:
		if len(r.Tests) > 0 {
			line("%s%s", Bad.Bold(true).Render(fmt.Sprintf("✗ It builds, and %d of %d tests pass", passed(r.Tests), len(r.Tests))), took)
		} else {
			line("%s%s", Bad.Bold(true).Render("✗ It builds, but crashes"), took)
		}
	case check.Output:
		line("%s%s", Bad.Bold(true).Render("✗ It runs, but prints something else"), took)
	case check.Survived:
		line("%s%s", Bad.Bold(true).Render("✗ Your tests pass, but a planted bug slipped through"), took)
	case check.NoTests:
		line("%s%s", Bad.Bold(true).Render("✗ No tests found yet"), took)
		line("%s", Prose("Write a function that starts with `Test` and takes `t *testing.T`.", width))
	case check.NoDatabase:
		line("%s", Bad.Bold(true).Render("✗ The database isn't ready"))
		line("%s", Prose(strings.TrimSpace(r.Raw), width))
	case check.Broken:
		line("%s", Bad.Bold(true).Render("✗ The Go toolchain couldn't check this"))
		line("%s", strings.TrimSpace(r.Raw))
		if strings.Contains(r.Raw, "dial tcp") || strings.Contains(r.Raw, "proxy.golang.org") {
			line("\n%s", Prose("A package has to be downloaded for this exercise, and that failed. Check your internet connection and try again.", width))
		}
	}

	const maxProblems = 3
	for i, p := range r.Problems {
		if i == maxProblems {
			line("\n%s", Dim.Render(fmt.Sprintf("… and %d more. Fix these first; the rest often disappear.", len(r.Problems)-i)))
			break
		}
		b.WriteString("\n" + problem(p, root, width))
	}

	if len(r.Tests) > 0 {
		b.WriteString("\n")
		for _, t := range r.Tests {
			mark := Good.Render("✓")
			if t.Skipped {
				mark = Dim.Render("-")
			} else if !t.Passed {
				mark = Bad.Render("✗")
			}
			line("%s %s", mark, testName(t.Name))
			if !t.Passed && t.Output != "" {
				line("%s", indent(hardWrap(Clip(t.Output, 14), width-4), Dim.Render("  │ ")))
			}
		}
	}
	if r.Crash != "" {
		line("\n%s", Bad.Render(r.Crash))
		if r.CrashAt != nil {
			b.WriteString(snippet(*r.CrashAt, root))
		}
		b.WriteString(tip(r.Tip, width))
	}
	if r.Status == check.Output || r.Status == check.Pass && r.Exercise.Mode == course.ModeRun {
		b.WriteString("\n" + output(r, width))
	}
	if len(r.Bugs) > 0 {
		line("\n%s", Bold.Render("Planted bugs"))
		for _, m := range r.Bugs {
			if m.Caught {
				line("%s caught: %s", Good.Render("✓"), m.Desc)
			} else {
				line("%s missed: %s", Bad.Render("✗"), m.Desc)
			}
		}
	}
	for _, n := range r.Notes {
		line("\n%s", Warn.Render("! ")+Prose(n, width-2))
	}
	return strings.TrimRight(b.String(), "\n")
}

func plural(n int, s string) string {
	if n == 1 {
		return s
	}
	return s + "s"
}

func passed(ts []check.Test) int {
	n := 0
	for _, t := range ts {
		if t.Passed {
			n++
		}
	}
	return n
}

func testName(s string) string {
	s = strings.TrimPrefix(s, "Test")
	s = strings.ReplaceAll(s, "_", " ")
	return strings.ReplaceAll(s, "/", Dim.Render(" › "))
}

func problem(p check.Problem, root string, width int) string {
	var b strings.Builder
	where := fmt.Sprintf("%s:%d", p.File, p.Line)
	if p.Col > 0 {
		where += fmt.Sprintf(":%d", p.Col)
	}
	if p.File != "" {
		b.WriteString(Accent.Render(where) + "\n")
		b.WriteString(snippet(p, root))
	}
	for line := range strings.Lines(p.Msg) {
		b.WriteString("  " + Bad.Render(strings.ReplaceAll(strings.TrimRight(line, "\n"), "\t", "    ")) + "\n")
	}
	b.WriteString(tip(p.Tip, width))
	return b.String()
}

func tip(t *explain.Tip, width int) string {
	if t == nil {
		return ""
	}
	return "\n" + indent(Prose(t.Why, width-4), "  ") + "\n" +
		"  " + Good.Render("→ ") + strings.TrimPrefix(indent(Prose(t.Fix, width-6), "    "), "    ") + "\n"
}

// snippet shows the line in question with one line of context and a pointer.
func snippet(p check.Problem, root string) string {
	data, err := os.ReadFile(root + "/" + p.File)
	if err != nil {
		return ""
	}
	lines := strings.Split(string(data), "\n")
	if p.Line < 1 || p.Line > len(lines) {
		return ""
	}
	var b strings.Builder
	for n := max(1, p.Line-1); n <= min(len(lines), p.Line+1); n++ {
		text := strings.ReplaceAll(strings.TrimRight(lines[n-1], "\r"), "\t", "    ")
		gutter := Dim.Render(fmt.Sprintf("%5d │ ", n))
		if n != p.Line {
			if strings.TrimSpace(text) != "" {
				b.WriteString(gutter + Dim.Render(text) + "\n")
			}
			continue
		}
		b.WriteString(gutter + text + "\n")
		if p.Col > 0 && p.Col-1 <= len(lines[n-1]) {
			before := strings.ReplaceAll(lines[n-1][:p.Col-1], "\t", "    ")
			b.WriteString(Dim.Render("      │ ") + strings.Repeat(" ", lipgloss.Width(before)) + Bad.Render("▲") + "\n")
		}
	}
	return b.String()
}

func output(r *check.Result, width int) string {
	var b strings.Builder
	got := strings.Split(strings.TrimRight(strings.ReplaceAll(r.Got, "\r\n", "\n"), "\n"), "\n")
	if r.Status == check.Pass {
		b.WriteString(Bold.Render("Program output") + "\n")
		b.WriteString(indent(Clip(strings.Join(got, "\n"), 30), Dim.Render("  │ ")) + "\n")
		return b.String()
	}
	want := strings.Split(strings.TrimRight(r.Exercise.Expect, "\n"), "\n")
	b.WriteString(Bold.Render("Your output, line by line") + "\n")
	for i := range max(len(got), len(want)) {
		if i == 30 {
			b.WriteString(Dim.Render("  …") + "\n")
			break
		}
		switch {
		case i < len(got) && i < len(want) && strings.TrimRight(got[i], " ") == strings.TrimRight(want[i], " "):
			b.WriteString(Good.Render("  ✓ ") + got[i] + "\n")
		default:
			if i < len(got) {
				b.WriteString(Bad.Render("  ✗ got  ") + got[i] + "\n")
			} else {
				b.WriteString(Bad.Render("  ✗ got  ") + Dim.Render("(nothing)") + "\n")
			}
			if i < len(want) {
				b.WriteString(Warn.Render("    want ") + want[i] + "\n")
			} else {
				b.WriteString(Warn.Render("    want ") + Dim.Render("(nothing more)") + "\n")
			}
		}
	}
	return b.String()
}

// Clip shortens long output.
func Clip(s string, lines int) string {
	parts := strings.Split(s, "\n")
	if len(parts) <= lines {
		return s
	}
	return strings.Join(parts[:lines], "\n") + "\n" + Dim.Render(fmt.Sprintf("… %d more lines (use --raw to see everything)", len(parts)-lines))
}

// Hints renders the first n hints.
func Hints(e *course.Exercise, n, width int) string {
	var b strings.Builder
	for i := range min(n, len(e.Hints)) {
		b.WriteString(Warn.Bold(true).Render(fmt.Sprintf("Hint %d of %d", i+1, len(e.Hints))) + "\n")
		b.WriteString(indent(Prose(e.Hints[i], width-2), "  ") + "\n\n")
	}
	if n >= len(e.Hints) && len(e.Docs) > 0 {
		b.WriteString(Dim.Render("Read more: "+strings.Join(e.Docs, "  ")) + "\n")
	}
	return strings.TrimRight(b.String(), "\n")
}

// Solution renders the reference solution.
func Solution(c *course.Course, e *course.Exercise) (string, error) {
	var b strings.Builder
	for _, f := range e.Edit {
		rel := e.RelSolution() + "/" + f
		data, err := os.ReadFile(c.Path(rel))
		if err != nil {
			return "", err
		}
		b.WriteString(Accent.Render(rel) + "\n\n" + strings.ReplaceAll(string(data), "\t", "    ") + "\n")
	}
	return strings.TrimRight(b.String(), "\n"), nil
}

// Mark is the status symbol of an exercise in lists.
func Mark(c *course.Course, s *state.State, e, current *course.Exercise) string {
	switch {
	case s.Solved(e.ID):
		return Good.Render("✓")
	case current != nil && e.ID == current.ID:
		return Accent.Bold(true).Render("▶")
	case s.Records[e.ID] != nil && s.Records[e.ID].Attempts > 0:
		return Warn.Render("◐")
	}
	return Dim.Render("·")
}

// Stats is the one-line summary.
func Stats(c *course.Course, s *state.State) string {
	done := s.SolvedIn(c.All)
	streak := ""
	if n := s.Streak(); n > 0 {
		streak = Warn.Render(fmt.Sprintf("   🔥 %d-day streak", n))
	}
	return fmt.Sprintf("%s %d/%d   %s   %s%s", Bar(done, len(c.All), 24), done, len(c.All),
		Accent.Render(state.Rank(done, len(c.All))), Warn.Render(fmt.Sprintf("%d XP", s.XP())), streak)
}
