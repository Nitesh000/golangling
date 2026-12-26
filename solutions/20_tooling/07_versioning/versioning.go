// versioning: Checkpoint: be the go command (one possible solution)

package versioning

import (
	"cmp"
	"fmt"
	"slices"
	"strconv"
	"strings"
)

type Change int

const (
	Fix Change = iota
	Feature
	Breaking
)

// Compare returns a negative number if a is older than b, 0 if they are equal,
// and a positive number if a is newer. Versions look like v1.2.3 or
// v1.2.3-beta.
func Compare(a, b string) int {
	na, pa := parse(a)
	nb, pb := parse(b)
	if c := slices.Compare(na, nb); c != 0 {
		return c
	}
	switch {
	case pa == pb:
		return 0
	case pa == "":
		return 1
	case pb == "":
		return -1
	}
	return cmp.Compare(pa, pb)
}

// NextVersion returns the version to publish after a change. Before v1.0.0
// nothing is promised yet, so a breaking change only raises the second number.
func NextVersion(current string, c Change) string {
	n, _ := parse(current)
	major, minor, patch := n[0], n[1], n[2]
	switch {
	case c == Breaking && major > 0:
		major, minor, patch = major+1, 0, 0
	case c == Breaking || c == Feature:
		minor, patch = minor+1, 0
	default:
		patch++
	}
	return fmt.Sprintf("v%d.%d.%d", major, minor, patch)
}

// BuildList returns the version of every module in the build. graph contains
// the requirements ("yaml@v1.2.0") of each module version. The key "main" holds
// those of the program itself.
func BuildList(graph map[string][]string) map[string]string {
	out := map[string]string{}
	seen := map[string]bool{}
	queue := slices.Clone(graph["main"])
	for len(queue) > 0 {
		mod := queue[0]
		queue = queue[1:]
		if seen[mod] {
			continue
		}
		seen[mod] = true
		name, version, _ := strings.Cut(mod, "@")
		if have, ok := out[name]; !ok || Compare(version, have) > 0 {
			out[name] = version
		}
		queue = append(queue, graph[mod]...)
	}
	return out
}

func parse(v string) (numbers []int, pre string) {
	core, pre, _ := strings.Cut(strings.TrimPrefix(v, "v"), "-")
	for _, p := range strings.Split(core, ".") {
		n, _ := strconv.Atoi(p)
		numbers = append(numbers, n)
	}
	return numbers, pre
}
