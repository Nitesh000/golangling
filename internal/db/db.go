// Package db looks after the Postgres container that the database exercises
// use. It is described in compose.yaml.
package db

import (
	"context"
	"errors"
	"fmt"
	"io"
	"net"
	"os"
	"os/exec"
	"strings"
	"sync"
	"time"
)

// URL is the address of the database. GOLANGLING_DB replaces it by a Postgres
// of your own, and GOLANGLING_DB_PORT changes only the port of the container.
func URL() string {
	if url := os.Getenv("GOLANGLING_DB"); url != "" {
		return url
	}
	return "postgres://gopher:gopher@" + address() + "/golangling?sslmode=disable"
}

func address() string {
	port := os.Getenv("GOLANGLING_DB_PORT")
	if port == "" {
		port = "15432"
	}
	return "127.0.0.1:" + port
}

// Own reports whether the learner uses a Postgres of their own.
func Own() bool { return os.Getenv("GOLANGLING_DB") != "" }

// Running reports whether a Postgres answers at the address of the container.
func Running() bool {
	conn, err := net.DialTimeout("tcp", address(), time.Second)
	if err != nil {
		return false
	}
	defer conn.Close()
	conn.SetDeadline(time.Now().Add(time.Second))
	// The question "do you speak TLS?". Only Postgres answers with S or N.
	answer := make([]byte, 1)
	if _, err := conn.Write([]byte{0, 0, 0, 8, 4, 210, 22, 47}); err != nil {
		return false
	}
	if _, err := io.ReadFull(conn, answer); err != nil {
		return false
	}
	return answer[0] == 'S' || answer[0] == 'N'
}

var mu sync.Mutex

// Start makes sure that the database is ready. The first time, Docker downloads
// Postgres, which can take a while. root is the folder of compose.yaml.
func Start(ctx context.Context, root string) error {
	mu.Lock() // several exercises can be checked at the same time
	defer mu.Unlock()
	if Own() || Running() {
		return nil
	}
	return compose(ctx, root, "up", "--detach", "--wait", "--quiet-pull")
}

// Stop removes the container and everything in it.
func Stop(ctx context.Context, root string) error { return compose(ctx, root, "down") }

func compose(ctx context.Context, root string, args ...string) error {
	if _, err := exec.LookPath("docker"); err != nil {
		return errors.New("this exercise uses Postgres in Docker, and Docker isn't installed. Get it from https://docs.docker.com/get-started/get-docker/ and check again")
	}
	cmd := exec.CommandContext(ctx, "docker", append([]string{"compose"}, args...)...)
	cmd.Dir = root
	cmd.WaitDelay = 2 * time.Second
	out, err := cmd.CombinedOutput()
	if err == nil {
		return nil
	}
	return explain(strings.TrimSpace(string(out)), err)
}

// explain turns the most common complaints of Docker into advice.
func explain(out string, err error) error {
	has := func(s string) bool { return strings.Contains(strings.ToLower(out), s) }
	switch {
	case has("permission denied"):
		return errors.New("you aren't allowed to use Docker. On Linux, add yourself to the group docker: https://docs.docker.com/engine/install/linux-postinstall/")
	case has("docker api") || has("docker daemon") || has("docker desktop is not running"):
		return errors.New("Docker is installed, but it isn't running. Start Docker and check again")
	case has("is not a docker command") || has("unknown flag: --detach") || has("unknown shorthand flag"):
		return errors.New("your Docker has no \"docker compose\". Install it: https://docs.docker.com/compose/install/")
	case has("port is already allocated") || has("address already in use"):
		return errors.New("another program uses the port of the database. Choose another one, for example GOLANGLING_DB_PORT=25432, and check again")
	}
	return fmt.Errorf("Postgres couldn't be started with Docker (%w):\n%s", err, out)
}
