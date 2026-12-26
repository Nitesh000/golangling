// Package editor opens files in whatever editor the learner is using.
package editor

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
)

// Command returns the command that opens path, and whether it takes over the
// terminal (vim does, VS Code doesn't). It returns nil when no editor is known.
//
// GOLANGLING_EDITOR wins, then the editor whose built-in terminal we run in,
// then $VISUAL and $EDITOR.
func Command(path string) (cmd *exec.Cmd, takesOver bool) {
	name := os.Getenv("GOLANGLING_EDITOR")
	if name == "" && os.Getenv("TERM_PROGRAM") == "vscode" {
		// VS Code forks set the same variable, so try the specific ones first.
		for _, c := range []string{"cursor", "windsurf", "code", "codium"} {
			if c != "code" && c != "codium" && !strings.Contains(strings.ToLower(os.Getenv("VSCODE_GIT_ASKPASS_NODE")+os.Getenv("__CFBundleIdentifier")), c) {
				continue
			}
			if _, err := exec.LookPath(c); err == nil {
				name = c
				break
			}
		}
	}
	if name == "" && os.Getenv("ZED_TERM") != "" {
		name = "zed"
	}
	for _, v := range []string{"VISUAL", "EDITOR"} {
		if name == "" {
			name = os.Getenv(v)
		}
	}
	args := strings.Fields(name)
	if len(args) == 0 {
		return nil, false
	}
	base := strings.TrimSuffix(filepath.Base(args[0]), ".exe")
	switch base {
	case "code", "codium", "cursor", "windsurf", "code-insiders":
		args = append(args, "-r")
	case "zed", "subl", "goland", "idea", "fleet", "gedit", "kate", "notepad":
	default:
		takesOver = true
	}
	return exec.Command(args[0], append(args[1:], path)...), takesOver
}
