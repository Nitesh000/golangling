// code_review: Checkpoint: "Looks good to me?"
//
// A colleague asks for a review: "It works, can you approve it quickly?" All their
// tests are green. But reviews aren't about the happy path.
//
// YOUR TASK: find and repair the 6 problems. The expected answers are:
//
//	201  stored
//	400  bad name
//	413  more than maxSize bytes, and nothing is stored
//	500  the text "internal error" and nothing else. Details go to s.Log.
//
// Check it:  go run . check code_review
// Stuck?     go run . hint code_review

package codereview

import (
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
)

const maxSize = 1 << 20

type Server struct {
	Dir string
	Log func(string)

	uploads map[string]int // user -> number of files
}

func New(dir string, log func(string)) *Server {
	return &Server{Dir: dir, Log: log, uploads: map[string]int{}}
}

// Count returns how many files a user has stored successfully.
func (s *Server) Count(user string) int {
	return s.uploads[user]
}

// Upload handles POST /files/{name}?user=...
func (s *Server) Upload(w http.ResponseWriter, r *http.Request) {
	name := r.PathValue("name")
	data, _ := io.ReadAll(r.Body)
	path := filepath.Join(s.Dir, name)
	if err := os.WriteFile(path, data, 0o644); err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
	}
	s.uploads[r.FormValue("user")]++
	w.WriteHeader(http.StatusCreated)
	fmt.Fprintln(w, "stored", name)
}
