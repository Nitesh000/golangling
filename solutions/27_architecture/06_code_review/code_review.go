// code_review: Checkpoint: "Looks good to me?" (one possible solution)

package codereview

import (
	"errors"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"sync"
)

const maxSize = 1 << 20

type Server struct {
	Dir string
	Log func(string)

	mu      sync.Mutex
	uploads map[string]int // user -> number of files
}

func New(dir string, log func(string)) *Server {
	return &Server{Dir: dir, Log: log, uploads: map[string]int{}}
}

// Count returns how many files a user has stored successfully.
func (s *Server) Count(user string) int {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.uploads[user]
}

// Upload handles POST /files/{name}?user=...
func (s *Server) Upload(w http.ResponseWriter, r *http.Request) {
	name := r.PathValue("name")
	if !filepath.IsLocal(name) || name != filepath.Base(name) {
		http.Error(w, "bad name", http.StatusBadRequest)
		return
	}
	data, err := io.ReadAll(http.MaxBytesReader(w, r.Body, maxSize))
	var tooBig *http.MaxBytesError
	if errors.As(err, &tooBig) {
		http.Error(w, "file too big", http.StatusRequestEntityTooLarge)
		return
	}
	if err != nil { // the client was cut off, so don't store half a file
		s.fail(w, err)
		return
	}
	if err := os.WriteFile(filepath.Join(s.Dir, name), data, 0o644); err != nil {
		s.fail(w, err)
		return
	}
	s.mu.Lock()
	s.uploads[r.URL.Query().Get("user")]++
	s.mu.Unlock()
	w.WriteHeader(http.StatusCreated)
	fmt.Fprintln(w, "stored", name)
}

func (s *Server) fail(w http.ResponseWriter, err error) {
	s.Log("upload: " + err.Error())
	http.Error(w, "internal error", http.StatusInternalServerError)
}
