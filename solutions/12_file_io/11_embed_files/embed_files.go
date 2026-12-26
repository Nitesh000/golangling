// embed_files: Files inside your program (one possible solution)

package embedfiles

import (
	"embed"
	"io/fs"
	"path"
	"strings"
)

//go:embed templates
var Templates embed.FS

// Names lists the templates in the folder templates of fsys, in alphabetical
// order and without ".txt". Other files don't count.
func Names(fsys fs.FS) ([]string, error) {
	files, err := fs.Glob(fsys, "templates/*.txt")
	if err != nil {
		return nil, err
	}
	var names []string
	for _, f := range files {
		names = append(names, strings.TrimSuffix(path.Base(f), ".txt"))
	}
	return names, nil
}

// Render returns a template with {name} replaced by who.
func Render(fsys fs.FS, name, who string) (string, error) {
	data, err := fs.ReadFile(fsys, "templates/"+name+".txt")
	if err != nil {
		return "", err
	}
	return strings.ReplaceAll(string(data), "{name}", who), nil
}
