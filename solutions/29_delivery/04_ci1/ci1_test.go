package ci1

import (
	_ "embed"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"go.yaml.in/yaml/v3"
)

//go:embed ci.yaml
var source []byte

type step struct {
	Uses, Run string
	With      map[string]string
}

type workflow struct {
	On          map[string]any
	Permissions any
	Jobs        map[string]struct{ Steps []step }
}

func load(t *testing.T) (w workflow, steps []step) {
	t.Helper()
	require.NoError(t, yaml.Unmarshal(source, &w), "this isn't valid YAML. It is picky about spaces")
	for _, j := range w.Jobs {
		steps = append(steps, j.Steps...)
	}
	return w, steps
}

// position returns the first step whose command or action contains all words.
func position(steps []step, words ...string) int {
next:
	for i, s := range steps {
		for _, w := range words {
			if !strings.Contains(s.Run+s.Uses, w) {
				continue next
			}
		}
		return i
	}
	return -1
}

func TestWhen(t *testing.T) {
	w, _ := load(t)
	assert.Contains(t, w.On, "push")
	assert.Contains(t, w.On, "pull_request", "changes should be checked BEFORE they are merged")
}

func TestPermissions(t *testing.T) {
	w, _ := load(t)
	assert.Equal(t, map[string]any{"contents": "read"}, w.Permissions)
}

func TestSteps(t *testing.T) {
	_, steps := load(t)
	setup := position(steps, "actions/setup-go@")
	require.GreaterOrEqual(t, setup, 0, "the version of Go is left to chance")
	assert.Equal(t, "go.mod", steps[setup].With["go-version-file"], "take the version from go.mod, then it is written in one place")
	for _, words := range [][]string{{"gofmt", "-l"}, {"go vet", "./..."}, {"go build", "./..."}, {"go test", "-race", "./..."}, {"govulncheck", "./..."}} {
		p := position(steps, words...)
		if assert.GreaterOrEqual(t, p, 0, "no step runs %s", strings.Join(words, " ")) {
			assert.Greater(t, p, setup, "%s runs before Go is installed", words[0])
		}
	}
}

func TestGofmtCanFail(t *testing.T) {
	_, steps := load(t)
	if p := position(steps, "gofmt", "-l"); assert.GreaterOrEqual(t, p, 0) {
		run := strings.TrimSpace(steps[p].Run)
		assert.False(t, strings.HasPrefix(run, "gofmt"), "gofmt -l only prints a list and always succeeds, so the step can't fail")
	}
}
