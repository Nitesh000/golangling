package ui

import (
	"strings"

	"github.com/charmbracelet/lipgloss"
)

// Logo is the plain text logo, also used by the website and the README. The
// README centres each line, so all lines need the same length: keep the spaces
// at the end.
const Logo = `  _.-----._                 _                   _ _             
 (_ O   O _)     __ _  ___ | | __ _ _ __   __ _| (_)_ __   __ _ 
  |  (_)  |     / _` + "`" + ` |/ _ \| |/ _` + "`" + ` | '_ \ / _` + "`" + ` | | | '_ \ / _` + "`" + ` |
  |  |U|  |    | (_| | (_) | | (_| | | | | (_| | | | | | | (_| |
 o|       |o    \__, |\___/|_|\__,_|_| |_|\__, |_|_|_| |_|\__, |
  '._____.'     |___/                     |___/           |___/ `

// logoSplit is the column where the gopher ends and the lettering begins.
const logoSplit = 13

// Banner is the logo in colour.
func Banner() string {
	shades := []lipgloss.AdaptiveColor{
		{Light: "#007d9c", Dark: "#9be8f7"}, {Light: "#007d9c", Dark: "#7fdcf0"}, {Light: "#00708c", Dark: "#5dc9e2"},
		{Light: "#00637c", Dark: "#3fb6d3"}, {Light: "#00566c", Dark: "#25a3c3"}, {Light: "#00495c", Dark: "#0f90b1"},
	}
	var out []string
	for i, line := range strings.Split(Logo, "\n") {
		out = append(out, Warn.Render(line[:logoSplit])+lipgloss.NewStyle().Foreground(shades[i]).Bold(true).Render(line[logoSplit:]))
	}
	return strings.Join(out, "\n")
}
