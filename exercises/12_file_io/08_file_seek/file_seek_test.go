package fileseek

import (
	"errors"
	"io"
	"os"
	"path/filepath"
	"testing"
)

func TestScores(t *testing.T) {
	path := filepath.Join(t.TempDir(), "scores.dat")
	// Players 0, 1 and 2 with 1, 2 and 258 points.
	raw := []byte{0, 0, 0, 0, 0, 0, 0, 1, 0, 0, 0, 0, 0, 0, 0, 2, 0, 0, 0, 0, 0, 0, 1, 2}
	if err := os.WriteFile(path, raw, 0o644); err != nil {
		t.Fatal(err)
	}
	f, err := os.OpenFile(path, os.O_RDWR, 0)
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()

	want := func(player int, score uint64) {
		t.Helper()
		if got, err := ReadScore(f, player); got != score || err != nil {
			t.Errorf("ReadScore(%d) = %d, %v, want %d", player, got, err, score)
		}
	}
	want(2, 258)
	want(0, 1)
	if err := WriteScore(f, 1, 9000); err != nil {
		t.Fatal(err)
	}
	want(0, 1)
	want(1, 9000)
	want(2, 258)
	if _, err := ReadScore(f, 3); !errors.Is(err, io.EOF) {
		t.Errorf("ReadScore behind the last player: err = %v, want io.EOF", err)
	}
	if info, _ := f.Stat(); info.Size() != 24 {
		t.Errorf("the file has %d bytes now, want 24", info.Size())
	}
}

func TestTail(t *testing.T) {
	path := filepath.Join(t.TempDir(), "app.log")
	if err := os.WriteFile(path, []byte("start\nwork\nstop\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	for n, want := range map[int64]string{5: "stop\n", 0: "", 1000: "start\nwork\nstop\n"} {
		if got, err := Tail(path, n); got != want || err != nil {
			t.Errorf("Tail(%d) = %q, %v, want %q", n, got, err, want)
		}
	}
	if _, err := Tail(path+".missing", 5); err == nil {
		t.Error("Tail on a missing file returned no error")
	}
}
