// idempotency: Pay only once (one possible solution)

package idempotency

import (
	"bytes"
	"io"
	"maps"
	"net/http"
	"sync"
)

// answer records what a handler writes.
type answer struct {
	header http.Header
	code   int
	body   bytes.Buffer
}

func (a *answer) Header() http.Header { return a.header }

func (a *answer) WriteHeader(code int) {
	if a.code == 0 {
		a.code = code
	}
}

func (a *answer) Write(p []byte) (int, error) {
	a.WriteHeader(http.StatusOK)
	return a.body.Write(p)
}

func (a *answer) send(w http.ResponseWriter) {
	maps.Copy(w.Header(), a.header)
	w.WriteHeader(a.code)
	w.Write(a.body.Bytes())
}

type entry struct {
	request []byte
	done    chan struct{} // closed when answer is complete
	answer  *answer
}

func Middleware(next http.Handler) http.Handler {
	var mu sync.Mutex
	entries := map[string]*entry{}

	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		key := r.Header.Get("Idempotency-Key")
		if key == "" {
			next.ServeHTTP(w, r)
			return
		}
		body, err := io.ReadAll(http.MaxBytesReader(w, r.Body, 1<<20))
		if err != nil {
			http.Error(w, "can't read the body", http.StatusBadRequest)
			return
		}
		r.Body = io.NopCloser(bytes.NewReader(body))

		mu.Lock()
		e, known := entries[key]
		if !known {
			e = &entry{request: body, done: make(chan struct{}), answer: &answer{header: http.Header{}}}
			entries[key] = e
		}
		mu.Unlock()

		if known {
			if !bytes.Equal(e.request, body) {
				http.Error(w, "this key was used for another request", http.StatusUnprocessableEntity)
				return
			}
			select {
			case <-e.done:
				w.Header().Set("Idempotent-Replay", "true")
				e.answer.send(w)
			case <-r.Context().Done():
			}
			return
		}

		finished := false
		defer func() {
			// Also when the handler panics: nobody may wait forever.
			if !finished || e.answer.code >= 500 {
				e.answer.WriteHeader(http.StatusInternalServerError)
				mu.Lock()
				delete(entries, key)
				mu.Unlock()
			}
			close(e.done)
		}()
		next.ServeHTTP(e.answer, r)
		e.answer.WriteHeader(http.StatusOK) // in case it wrote nothing
		finished = true
		e.answer.send(w)
	})
}
