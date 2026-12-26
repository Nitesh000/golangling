package buildtags

import (
	"go/build"
	"runtime"
	"slices"
	"testing"
)

func files(t *testing.T, goos string, tags ...string) []string {
	t.Helper()
	ctx := build.Default
	ctx.GOOS, ctx.BuildTags = goos, tags
	var out []string
	for _, f := range []string{"debug_off.go", "debug_on.go", "opener_darwin.go", "opener_other.go", "opener_windows.go"} {
		ok, err := ctx.MatchFile(".", f)
		if err != nil {
			t.Fatal(err)
		}
		if ok {
			out = append(out, f)
		}
	}
	return out
}

func TestFilesPerSystem(t *testing.T) {
	for goos, want := range map[string]string{
		"linux": "opener_other.go", "freebsd": "opener_other.go", "darwin": "opener_darwin.go", "windows": "opener_windows.go",
	} {
		if got := files(t, goos); !slices.Equal(got, []string{"debug_off.go", want}) {
			t.Errorf("on %s Go uses %v, want debug_off.go and %s", goos, got, want)
		}
		if got := files(t, goos, "debug"); !slices.Equal(got, []string{"debug_on.go", want}) {
			t.Errorf("on %s with -tags debug Go uses %v, want debug_on.go and %s", goos, got, want)
		}
	}
}

func TestThisComputer(t *testing.T) {
	if Opener == "" || Debug {
		t.Errorf("on %s: Opener = %q, Debug = %v", runtime.GOOS, Opener, Debug)
	}
}
