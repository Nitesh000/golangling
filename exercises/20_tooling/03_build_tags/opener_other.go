// build_tags: One program, three systems
//
// Some code differs per system. Go picks the right files when it builds:
//
//	opener_windows.go    only on Windows, because of its name
//	//go:build linux     only on Linux, because of this first line
//	//go:build debug     only with: go build -tags debug
//
// You can combine tags with !, && and ||.
//
// At the moment two files define the same name, so nothing compiles.
//
// YOUR TASK: add a build tag to this file, and to debug_on.go and debug_off.go.
//
// Check it:  go run . check build_tags
// Stuck?     go run . hint build_tags

// TODO: the build tag goes here, before the package line.

package buildtags

// Opener is the command that opens a web page.
const Opener = "xdg-open"
