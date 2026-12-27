package db

import (
	"errors"
	"strings"
	"testing"
)

func TestURL(t *testing.T) {
	t.Setenv("GOLANGLING_DB", "")
	t.Setenv("GOLANGLING_DB_PORT", "25432")
	if got := URL(); !strings.Contains(got, "@127.0.0.1:25432/") {
		t.Errorf("the port is missing in %s", got)
	}
	t.Setenv("GOLANGLING_DB", "postgres://me@example.com/x")
	if got := URL(); got != "postgres://me@example.com/x" || !Own() {
		t.Errorf("GOLANGLING_DB is ignored: %s", got)
	}
}

func TestExplain(t *testing.T) {
	for out, want := range map[string]string{
		"failed to connect to the docker API at unix:///var/run/docker.sock":                         "isn't running",
		"Cannot connect to the Docker daemon at unix:///x. Is the docker daemon running?":            "isn't running",
		"permission denied while trying to connect to the docker API at unix:///var/run/docker.sock": "group docker",
		"docker: 'compose' is not a docker command.":                                                 "docker compose",
		"Bind for 127.0.0.1:15432 failed: port is already allocated":                                 "GOLANGLING_DB_PORT",
		"something new": "something new",
	} {
		if got := explain(out, errors.New("exit status 1")).Error(); !strings.Contains(got, want) {
			t.Errorf("%q\n  gives %q\n  without %q", out, got, want)
		}
	}
}
