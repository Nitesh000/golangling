package codereview

import (
	"errors"
	"fmt"
	"io"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"testing"
	"testing/iotest"

	"github.com/stretchr/testify/assert"
)

func post(s *Server, name string, body io.Reader) *httptest.ResponseRecorder {
	req := httptest.NewRequest("POST", "/files/x?user=ada", body)
	req.SetPathValue("name", name)
	rec := httptest.NewRecorder()
	s.Upload(rec, req)
	return rec
}

func setup(t *testing.T) (*Server, *[]string) {
	log := &[]string{}
	dir := filepath.Join(t.TempDir(), "files")
	assert.NoError(t, os.Mkdir(dir, 0o755))
	return New(dir, func(s string) { *log = append(*log, s) }), log
}

func TestHappyPath(t *testing.T) {
	s, _ := setup(t)
	assert.Equal(t, 201, post(s, "a.txt", strings.NewReader("hi")).Code)
	data, _ := os.ReadFile(filepath.Join(s.Dir, "a.txt"))
	assert.Equal(t, "hi", string(data))
	assert.Equal(t, 1, s.Count("ada"))
}

func TestEvilNames(t *testing.T) {
	s, _ := setup(t)
	for _, name := range []string{"../evil.txt", "..", "", "a/../../evil.txt"} {
		assert.Equal(t, 400, post(s, name, strings.NewReader("x")).Code, "name %q", name)
	}
	assert.NoFileExists(t, filepath.Join(s.Dir, "..", "evil.txt"))
	assert.Zero(t, s.Count("ada"))
}

func TestHugeFile(t *testing.T) {
	s, _ := setup(t)
	assert.Equal(t, 413, post(s, "big", strings.NewReader(strings.Repeat("x", maxSize+1))).Code)
	assert.NoFileExists(t, filepath.Join(s.Dir, "big"))
	assert.Equal(t, 201, post(s, "ok", strings.NewReader(strings.Repeat("x", maxSize))).Code)
}

func TestBrokenUpload(t *testing.T) {
	s, _ := setup(t)
	rec := post(s, "half", io.MultiReader(strings.NewReader("half a f"), iotest.ErrReader(errors.New("connection reset"))))
	assert.Equal(t, 500, rec.Code)
	assert.NoFileExists(t, filepath.Join(s.Dir, "half"), "half a file is worse than none")
}

func TestDiskProblem(t *testing.T) {
	s, log := setup(t)
	s.Dir = filepath.Join(s.Dir, "missing")
	rec := post(s, "a.txt", strings.NewReader("hi"))
	assert.Equal(t, 500, rec.Code)
	assert.Equal(t, "internal error\n", rec.Body.String(), "the answer shows internal details, or goes on after the error")
	assert.Zero(t, s.Count("ada"), "a failed upload was counted")
	assert.Len(t, *log, 1, "the details belong in the log")
}

func TestManyUsers(t *testing.T) {
	s, _ := setup(t)
	var wg sync.WaitGroup
	for i := range 30 {
		wg.Go(func() { post(s, fmt.Sprint("f", i), strings.NewReader("x")) })
	}
	wg.Wait()
	assert.Equal(t, 30, s.Count("ada"))
}
