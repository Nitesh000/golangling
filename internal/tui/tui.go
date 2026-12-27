// Package tui is the interactive dashboard: a map of the course and a
// workbench that re-checks the current exercise whenever a file is saved.
package tui

import (
	"context"
	"fmt"
	"io/fs"
	"path/filepath"
	"strings"
	"time"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"

	"github.com/Nitesh000/golangling/internal/check"
	"github.com/Nitesh000/golangling/internal/course"
	"github.com/Nitesh000/golangling/internal/editor"
	"github.com/Nitesh000/golangling/internal/state"
	"github.com/Nitesh000/golangling/internal/ui"
)

type screen int

const (
	home screen = iota
	work
)

type pane int

const (
	paneResult pane = iota
	paneHints
	paneSolution
	paneRaw
)

type (
	checked struct {
		seq int
		res *check.Result
	}
	pollTick struct{}
	spinTick struct{}
	edited   struct{ err error }
)

type model struct {
	c      *course.Course
	s      *state.State
	runner check.Checker

	w, h   int
	screen screen

	// home
	cursor    int // index into visible()
	filter    string
	filtering bool

	// work
	ex        *course.Exercise
	res       *check.Result
	running   bool
	cancel    context.CancelFunc
	seq       int
	files     string // fingerprint of the exercise folder
	pane      pane
	scroll    int
	confirm   string // pending yes/no question: "solution" or "reset"
	flash     string
	earned    int
	spin      int
	solvedNow bool
}

// Run starts the dashboard. With direct it opens the current exercise at once.
func Run(c *course.Course, s *state.State, direct bool) error {
	m := &model{c: c, s: s, runner: check.Checker{Course: c}, w: 100, h: 30}
	m.focus(s.CurrentExercise(c))
	if direct {
		m.screen = work
	}
	_, err := tea.NewProgram(m, tea.WithAltScreen()).Run()
	if m.cancel != nil {
		m.cancel()
	}
	if err != nil {
		return err
	}
	return s.Save()
}

func (m *model) Init() tea.Cmd {
	if m.screen == work {
		return tea.Batch(poll(), m.enter(m.selected()))
	}
	return poll()
}

func poll() tea.Cmd {
	return tea.Tick(300*time.Millisecond, func(time.Time) tea.Msg { return pollTick{} })
}

func spin() tea.Cmd {
	return tea.Tick(100*time.Millisecond, func(time.Time) tea.Msg { return spinTick{} })
}

// --- state changes ----------------------------------------------------------

func (m *model) visible() []*course.Exercise {
	if m.filter == "" {
		return m.c.All
	}
	var out []*course.Exercise
	q := strings.ToLower(m.filter)
	for _, e := range m.c.All {
		text := strings.ToLower(strings.Join(append([]string{e.ID, e.Title, e.Kind, e.Chapter.Title}, e.Concepts...), " "))
		if strings.Contains(text, q) {
			out = append(out, e)
		}
	}
	return out
}

func (m *model) selected() *course.Exercise {
	v := m.visible()
	if len(v) == 0 {
		return nil
	}
	m.cursor = max(0, min(m.cursor, len(v)-1))
	return v[m.cursor]
}

func (m *model) focus(e *course.Exercise) {
	m.filter = ""
	m.cursor = e.Number - 1
}

// enter opens an exercise on the workbench and checks it.
func (m *model) enter(e *course.Exercise) tea.Cmd {
	if e == nil {
		return nil
	}
	m.focus(e)
	m.screen, m.ex, m.res, m.pane, m.scroll = work, e, nil, paneResult, 0
	m.confirm, m.flash, m.earned, m.solvedNow = "", "", 0, false
	m.s.Current = e.ID
	m.save()
	return m.check()
}

func (m *model) check() tea.Cmd {
	if m.cancel != nil {
		m.cancel()
	}
	ctx, cancel := context.WithCancel(context.Background())
	m.cancel = cancel
	m.seq++
	seq, ex := m.seq, m.ex
	m.files = fingerprint(m.c.Path(ex.RelDir()))
	wasRunning := m.running
	m.running = true
	cmd := func() tea.Msg { return checked{seq, m.runner.Check(ctx, ex)} }
	if wasRunning {
		return cmd
	}
	return tea.Batch(cmd, spin())
}

// fingerprint changes when any file in dir is saved.
func fingerprint(dir string) string {
	var b strings.Builder
	_ = filepath.WalkDir(dir, func(p string, d fs.DirEntry, err error) error {
		if err != nil || d.IsDir() || strings.HasPrefix(d.Name(), ".") || strings.HasSuffix(p, "~") {
			return nil
		}
		if info, err := d.Info(); err == nil {
			fmt.Fprintf(&b, "%s %d %d\n", p, info.Size(), info.ModTime().UnixNano())
		}
		return nil
	})
	return b.String()
}

func (m *model) save() {
	if err := m.s.Save(); err != nil {
		m.flash = "Couldn't save your progress: " + err.Error()
	}
}

func (m *model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		m.w, m.h = msg.Width, msg.Height
	case pollTick:
		if m.screen == work && fingerprint(m.c.Path(m.ex.RelDir())) != m.files {
			m.pane, m.scroll, m.flash = paneResult, 0, ""
			return m, tea.Batch(poll(), m.check())
		}
		return m, poll()
	case spinTick:
		if m.running {
			m.spin++
			return m, spin()
		}
	case checked:
		if msg.seq != m.seq {
			return m, nil // a newer check is on its way
		}
		m.running, m.res = false, msg.res
		if msg.res.OK() {
			if !m.s.Solved(m.ex.ID) {
				m.earned = m.s.MarkSolved(m.ex)
				m.solvedNow = true
			}
		} else if !m.s.Solved(m.ex.ID) && m.c.Touched(m.ex) {
			if msg.res.Status != check.NoDatabase {
				m.s.Get(m.ex.ID).Attempts++
			}
		}
		m.save()
	case edited:
		if msg.err != nil {
			m.flash = "Your editor reported a problem: " + msg.err.Error()
		}
	case tea.KeyMsg:
		return m, m.key(msg)
	}
	return m, nil
}

func (m *model) key(k tea.KeyMsg) tea.Cmd {
	if k.String() == "ctrl+c" {
		return tea.Quit
	}
	if m.screen == home {
		return m.homeKey(k)
	}
	return m.workKey(k)
}

func (m *model) homeKey(k tea.KeyMsg) tea.Cmd {
	key := k.String()
	if m.filtering {
		switch k.Type {
		case tea.KeyEnter:
			m.filtering = false
		case tea.KeyEsc:
			m.filtering, m.filter, m.cursor = false, "", 0
		case tea.KeyBackspace:
			if r := []rune(m.filter); len(r) > 0 {
				m.filter = string(r[:len(r)-1])
			}
			m.cursor = 0
		case tea.KeyUp:
			m.cursor--
		case tea.KeyDown:
			m.cursor++
		case tea.KeyRunes, tea.KeySpace:
			m.filter += string(k.Runes)
			m.cursor = 0
		}
		m.selected() // clamp the cursor
		return nil
	}
	switch key {
	case "q":
		return tea.Quit
	case "esc":
		if e := m.selected(); e != nil {
			m.focus(e)
		} else {
			m.filter, m.cursor = "", 0
		}
	case "up", "k":
		m.cursor--
	case "down", "j":
		m.cursor++
	case "right", "l", "tab", "pgdown":
		m.jump(1)
	case "left", "h", "shift+tab", "pgup":
		m.jump(-1)
	case "g", "home":
		m.cursor = 0
	case "G", "end":
		m.cursor = len(m.c.All)
	case "/":
		m.filtering, m.filter, m.cursor = true, "", 0
	case "c":
		return m.enter(m.s.CurrentExercise(m.c))
	case "n":
		if e := m.s.NextUnsolved(m.c, nil); e != nil {
			m.focus(e)
		}
	case "enter", " ":
		return m.enter(m.selected())
	}
	m.selected()
	return nil
}

// jump moves the cursor to the first exercise of the next or previous chapter.
func (m *model) jump(dir int) {
	v := m.visible()
	e := m.selected()
	if e == nil {
		return
	}
	i := m.cursor
	for i >= 0 && i < len(v) && v[i].Chapter == e.Chapter {
		i += dir
	}
	if i < 0 || i >= len(v) {
		return
	}
	for dir < 0 && i > 0 && v[i-1].Chapter == v[i].Chapter {
		i--
	}
	m.cursor = i
}

func (m *model) workKey(k tea.KeyMsg) tea.Cmd {
	key := k.String()
	if m.confirm != "" {
		what := m.confirm
		m.confirm = ""
		if key != "y" && key != "Y" {
			return nil
		}
		if what == "solution" {
			m.s.Get(m.ex.ID).Peeked = true
			m.save()
			m.show(paneSolution)
			return nil
		}
		if _, err := m.c.Reset(m.ex); err != nil {
			m.flash = err.Error()
			return nil
		}
		delete(m.s.Records, m.ex.ID)
		cmd := m.enter(m.ex)
		m.flash = "Back to the start. Your version is in .golangling/backup/" + m.ex.ID
		return cmd
	}
	m.flash = ""
	switch key {
	case "q":
		return tea.Quit
	case "esc":
		if m.pane != paneResult {
			m.show(paneResult)
			return nil
		}
		m.screen = home
	case "m":
		m.screen = home
	case "h":
		rec := m.s.Get(m.ex.ID)
		if (m.pane == paneHints || rec.Hints == 0) && rec.Hints < len(m.ex.Hints) {
			rec.Hints++
			m.save()
		}
		m.show(paneHints)
	case "s":
		if m.pane == paneSolution {
			m.show(paneResult)
		} else if m.s.Solved(m.ex.ID) || m.s.Get(m.ex.ID).Peeked {
			m.show(paneSolution)
		} else {
			m.confirm = "solution"
		}
	case "v":
		if m.pane == paneRaw {
			m.show(paneResult)
		} else {
			m.show(paneRaw)
		}
	case "r", "enter", " ":
		if (key == "enter" || key == " ") && m.res != nil && m.res.OK() {
			return m.next()
		}
		m.show(paneResult)
		return m.check()
	case "R":
		m.confirm = "reset"
	case "n":
		return m.next()
	case "]", "right", "l":
		if m.ex.Number < len(m.c.All) {
			return m.enter(m.c.All[m.ex.Number])
		}
	case "[", "left", "p":
		if m.ex.Number > 1 {
			return m.enter(m.c.All[m.ex.Number-2])
		}
	case "e", "o":
		cmd, takesOver := editor.Command(m.c.Path(m.ex.MainFile()))
		if cmd == nil {
			m.flash = "Set GOLANGLING_EDITOR (for example to \"code\") to open files from here."
			return nil
		}
		if takesOver {
			return tea.ExecProcess(cmd, func(err error) tea.Msg { return edited{err} })
		}
		m.flash = "Opening " + m.ex.MainFile()
		return func() tea.Msg { return edited{cmd.Run()} }
	case "down", "j":
		m.scroll++
	case "up", "k":
		m.scroll--
	case "pgdown", "ctrl+d":
		m.scroll += m.h / 2
	case "pgup", "ctrl+u":
		m.scroll -= m.h / 2
	case "g", "home":
		m.scroll = 0
	}
	return nil
}

func (m *model) show(p pane) { m.pane, m.scroll = p, 0 }

func (m *model) next() tea.Cmd {
	e := m.s.NextUnsolved(m.c, m.ex)
	if e == nil {
		m.flash = "Everything is solved. You finished the course!"
		return nil
	}
	return m.enter(e)
}

// --- drawing ----------------------------------------------------------------

func (m *model) View() string {
	if m.w < 50 || m.h < 14 {
		return "Please make this window a little bigger."
	}
	if m.screen == home {
		return m.viewHome()
	}
	return m.viewWork()
}

func keys(pairs ...string) string {
	var parts []string
	for i := 0; i+1 < len(pairs); i += 2 {
		parts = append(parts, ui.Accent.Bold(true).Render(pairs[i])+" "+ui.Dim.Render(pairs[i+1]))
	}
	return strings.Join(parts, "  ")
}

// fit cuts or pads text to exactly n lines and cuts lines that are too wide.
func fit(lines []string, width, n int) string {
	if len(lines) > n {
		lines = lines[:n]
	}
	cut := lipgloss.NewStyle().MaxWidth(width)
	out := make([]string, n)
	for i, l := range lines {
		out[i] = cut.Render(l)
	}
	return strings.Join(out, "\n")
}

func (m *model) banner() string {
	return ui.Title.Render("golangling") + "  " + ui.Stats(m.c, m.s)
}

func (m *model) viewHome() string {
	top := m.banner()
	if m.h >= 34 && m.w >= 80 {
		top = ui.Banner() + "\n\n " + ui.Stats(m.c, m.s)
	}
	body := m.h - 4 - lipgloss.Height(top)
	sel := m.selected()
	leftW := min(48, max(44, m.w/2))
	if m.w < 80 {
		leftW = m.w / 2
	}
	cur := m.s.CurrentExercise(m.c)

	var lines []string
	at := 0
	shown := m.visible()
	byChapter := map[*course.Chapter][]*course.Exercise{}
	for _, e := range shown {
		byChapter[e.Chapter] = append(byChapter[e.Chapter], e)
	}
	part := ""
	for _, ch := range m.c.Chapters {
		list := byChapter[ch]
		if len(list) == 0 {
			continue
		}
		if ch.Part != part {
			part = ch.Part
			lines = append(lines, ui.Dim.Render(strings.ToUpper(part)))
		}
		open := m.filter != "" || sel != nil && sel.Chapter == ch
		done := m.s.SolvedIn(ch.Exercises)
		name := fmt.Sprintf("%-26s", ch.Title)
		switch {
		case open:
			name = ui.Title.Render(name)
		case done == len(ch.Exercises):
			name = ui.Good.Render(name)
		}
		lines = append(lines, fmt.Sprintf(" %s %s %s", name, ui.Bar(done, len(ch.Exercises), 8), ui.Dim.Render(fmt.Sprintf("%d/%d", done, len(ch.Exercises)))))
		if !open {
			continue
		}
		for _, e := range list {
			text := fmt.Sprintf("%3d %s", e.Number, e.Title)
			if e == sel {
				at = len(lines)
				text = lipgloss.NewStyle().Reverse(true).Render(" " + text + " ")
			} else {
				text = " " + text
			}
			lines = append(lines, fmt.Sprintf("   %s%s", ui.Mark(m.c, m.s, e, cur), text))
		}
	}
	if len(lines) == 0 {
		lines = []string{"", ui.Dim.Render(" Nothing matches \"" + m.filter + "\"")}
	}
	if first := at - body/2; first > 0 && len(lines) > body {
		lines = lines[min(first, len(lines)-body):]
	}
	left := lipgloss.NewStyle().Width(leftW).Render(fit(lines, leftW-1, body))

	rightW := m.w - leftW - 5
	right := ""
	if sel != nil {
		right = m.details(sel, rightW)
	}
	right = ui.Box.Width(rightW + 2).Render(fit(strings.Split(right, "\n"), rightW, body-2))

	foot := keys("↑↓", "move", "←→", "chapter", "enter", "open", "c", "continue", "n", "next unsolved", "/", "search", "q", "quit")
	if m.filtering {
		foot = ui.Accent.Render("search: ") + m.filter + "█  " + keys("enter", "done", "esc", "clear")
	} else if m.filter != "" {
		foot = ui.Accent.Render("search: ") + m.filter + "  " + keys("enter", "open", "esc", "clear")
	}
	return top + "\n\n" + lipgloss.JoinHorizontal(lipgloss.Top, left, right) + "\n\n" + fit([]string{" " + foot}, m.w, 1)
}

func (m *model) details(e *course.Exercise, width int) string {
	var b strings.Builder
	b.WriteString(ui.Title.Render(e.Title) + "\n")
	b.WriteString(ui.Kind(e.Kind) + "   " + ui.Level(e.Level) + "   " + ui.Dim.Render(fmt.Sprintf("%d XP", e.Level*10)) + "\n\n")
	b.WriteString(ui.Bold.Render("You'll practise") + "\n")
	for _, c := range e.Concepts {
		b.WriteString("  • " + c + "\n")
	}
	b.WriteString("\n" + ui.Bold.Render("File") + "\n  " + ui.Accent.Render(e.MainFile()) + "\n\n")
	if r := m.s.Records[e.ID]; r != nil {
		switch {
		case !r.SolvedAt.IsZero():
			b.WriteString(ui.Good.Render(fmt.Sprintf("✓ Solved on %s for %d XP", r.SolvedAt.Format("2 Jan 2006"), r.XP)) + "\n\n")
		case r.Attempts > 0:
			b.WriteString(ui.Warn.Render("◐ In progress") + "\n\n")
		}
	}
	b.WriteString(ui.Dim.Render("About this chapter") + "\n" + ui.Prose(e.Chapter.Summary, width) + "\n")
	return b.String()
}

var spinner = []string{"⠋", "⠙", "⠹", "⠸", "⠼", "⠴", "⠦", "⠧", "⠇", "⠏"}

func (m *model) viewWork() string {
	width := min(m.w-2, 110)
	head := m.banner() + "\n\n" + ui.Header(m.ex, len(m.c.All)) + "\n" + ui.Accent.Render(m.ex.MainFile()) + "\n" +
		ui.Dim.Render(strings.Repeat("─", width))

	var content string
	switch m.pane {
	case paneHints:
		content = ui.Hints(m.ex, m.s.Get(m.ex.ID).Hints, width)
		if left := len(m.ex.Hints) - m.s.Get(m.ex.ID).Hints; left > 0 {
			content += "\n\n" + ui.Dim.Render(fmt.Sprintf("Press h for the next hint (%d left).", left))
		}
	case paneSolution:
		text, err := ui.Solution(m.c, m.ex)
		if err != nil {
			text = err.Error()
		}
		content = text
	case paneRaw:
		if m.res != nil {
			content = ui.Dim.Render("Untouched output of the go command") + "\n\n" + strings.ReplaceAll(m.res.Raw, "\t", "    ")
		}
	default:
		content = m.resultPane(width)
	}
	lines := strings.Split(content, "\n")
	body := m.h - lipgloss.Height(head) - 3
	m.scroll = max(0, min(m.scroll, len(lines)-body))
	more := ""
	if len(lines) > body {
		more = ui.Dim.Render(fmt.Sprintf("  (%d%%, ↑↓ scroll)", min(100, (m.scroll+body)*100/len(lines))))
	}
	lines = lines[m.scroll:]

	status := ui.Dim.Render("Watching: save the file to check it.") + more
	if m.running {
		status = ui.Accent.Render(spinner[m.spin%len(spinner)]+" Checking…") + more
	}
	switch {
	case m.confirm == "solution":
		status = ui.Warn.Render("Show the solution? You'd earn half the XP, and a hint may be enough. ") + keys("y", "show it", "any key", "keep trying")
	case m.confirm == "reset":
		status = ui.Warn.Render("Start this exercise over? A backup is kept. ") + keys("y", "reset", "any key", "cancel")
	case m.flash != "":
		status = ui.Warn.Render(m.flash)
	}
	foot := keys("n", "next", "h", "hint", "e", "edit", "s", "solution", "r", "re-check", "v", "raw", "R", "reset", "[ ]", "browse", "m", "map", "q", "quit")
	if m.w < 92 {
		foot = keys("n", "next", "h", "hint", "e", "edit", "s", "solution", "r", "check", "R", "reset", "m", "map", "q", "quit")
	}
	return head + "\n" + fit(lines, m.w-1, body) + "\n" + fit([]string{status, foot}, m.w-1, 2)
}

func (m *model) resultPane(width int) string {
	if m.res == nil {
		if m.ex.Database {
			return ui.Dim.Render("First check. This exercise uses Postgres in Docker, which golangling starts for you. The first time it is downloaded (about 125 MB), so this can take a few minutes.")
		}
		return ui.Dim.Render("First check. New packages may need to be downloaded and compiled, so this can take a moment.")
	}
	out := ui.Result(m.res, m.c.Root, width)
	if !m.res.OK() {
		return out
	}
	extra := ""
	if m.solvedNow {
		extra = ui.Warn.Bold(true).Render(fmt.Sprintf("  +%d XP", m.earned))
	}
	done := m.s.SolvedIn(m.ex.Chapter.Exercises)
	tail := fmt.Sprintf("\n\n%s %s %d/%d%s", m.ex.Chapter.Title, ui.Bar(done, len(m.ex.Chapter.Exercises), 20), done, len(m.ex.Chapter.Exercises), extra)
	if done == len(m.ex.Chapter.Exercises) {
		tail += "\n" + ui.Good.Bold(true).Render("Chapter complete! 🎉")
	}
	return out + tail + "\n\n" + keys("n", "next exercise", "s", "compare with our solution")
}
