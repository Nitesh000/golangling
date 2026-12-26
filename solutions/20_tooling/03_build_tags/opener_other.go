// build_tags: One program, three systems (one possible solution)

//go:build !darwin && !windows

package buildtags

// Opener is the command that opens a web page.
const Opener = "xdg-open"
