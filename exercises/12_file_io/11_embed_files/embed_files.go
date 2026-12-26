// embed_files: Files inside your program
//
// Programs often need templates, web pages or SQL files. go:embed puts them
// INTO the program when it is built, so there is one file to ship and nothing
// to lose:
//
//	//go:embed images
//	var images embed.FS
//
// embed.FS is an fs.FS, like os.DirFS("folder"). Functions that take an fs.FS
// don't care where the files come from, which also makes them easy to test.
//
// YOUR TASK: embed the folder templates, then write Names and Render.
//
// Check it:  go run . check embed_files
// Stuck?     go run . hint embed_files

package embedfiles

import (
	"embed"
	"io/fs"
)

// TODO: the embed line is missing.
var Templates embed.FS

// Names lists the templates in the folder templates of fsys, in alphabetical
// order and without ".txt". Other files don't count.
func Names(fsys fs.FS) ([]string, error) {
	// TODO
	return nil, nil
}

// Render returns a template with {name} replaced by who.
func Render(fsys fs.FS, name, who string) (string, error) {
	// TODO
	return "", nil
}
