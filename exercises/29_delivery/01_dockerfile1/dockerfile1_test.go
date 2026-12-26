package dockerfile1

import (
	_ "embed"
	"regexp"
	"strings"
	"testing"
)

//go:embed Dockerfile
var source string

// steps returns the instructions without comments, with joined lines.
func steps() (out []string) {
	src := strings.ReplaceAll(strings.ReplaceAll(source, "\r\n", "\n"), "\\\n", " ")
	for _, l := range strings.Split(src, "\n") {
		if l = strings.Join(strings.Fields(l), " "); l != "" && !strings.HasPrefix(l, "#") {
			out = append(out, l)
		}
	}
	return out
}

func find(re string) int {
	for i, s := range steps() {
		if regexp.MustCompile("(?i)" + re).MatchString(s) {
			return i
		}
	}
	return -1
}

func lastStage() []string {
	all := steps()
	start := 0
	for i, s := range all {
		if strings.HasPrefix(strings.ToUpper(s), "FROM ") {
			start = i
		}
	}
	return all[start:]
}

func TestStages(t *testing.T) {
	last := lastStage()
	if len(last) == len(steps()) {
		t.Fatal("there is only one stage, so the compiler is part of the final image")
	}
	if !regexp.MustCompile(`(?i)^FROM (scratch|gcr\.io/distroless/static\S*|alpine:\S+)`).MatchString(last[0]) {
		t.Errorf("the final image should be tiny (distroless/static or scratch), not %q", last[0])
	}
	if find(`^COPY --from=\S+ `) < 0 {
		t.Error("the program is never copied out of the first stage")
	}
}

func TestVersions(t *testing.T) {
	for _, s := range steps() {
		if regexp.MustCompile(`(?i)^FROM golang(:latest)?( |$)`).MatchString(s) {
			t.Errorf("%q: latest means something else tomorrow. Name a version", s)
		}
	}
}

func TestCaching(t *testing.T) {
	mod, download, all := find(`^COPY go\.mod`), find(`^RUN .*go mod download`), find(`^COPY \. `)
	if mod < 0 || download < mod || all < download {
		t.Error("copy go.mod and go.sum, download the packages, and only then copy the rest")
	}
}

func TestStaticProgram(t *testing.T) {
	if find(`CGO_ENABLED=0`) < 0 {
		t.Error("the program may need a C library, which the final image doesn't have")
	}
}

func TestSafety(t *testing.T) {
	if find(`password|carrot123`) >= 0 {
		t.Error("the password is still in the image")
	}
	last := strings.Join(lastStage(), "\n")
	if !regexp.MustCompile(`(?mi)^USER \S+`).MatchString(last) || regexp.MustCompile(`(?mi)^USER (root|0)`).MatchString(last) {
		t.Error("the program runs as root")
	}
	if !regexp.MustCompile(`(?mi)^(ENTRYPOINT|CMD) \["/`).MatchString(last) {
		t.Error("start the program without a shell, or it never hears SIGTERM")
	}
}
