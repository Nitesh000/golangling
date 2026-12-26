// rest_api: Checkpoint: a to-do API (one possible solution)

package restapi

import (
	"cmp"
	"encoding/json"
	"maps"
	"net/http"
	"slices"
	"strconv"
	"strings"
	"sync"
)

type Todo struct {
	ID    int    `json:"id"`
	Title string `json:"title"`
	Done  bool   `json:"done"`
}

type api struct {
	mu    sync.Mutex
	last  int
	todos map[int]Todo
}

func NewAPI() http.Handler {
	a := &api{todos: map[int]Todo{}}
	mux := http.NewServeMux()
	mux.HandleFunc("POST /todos", a.create)
	mux.HandleFunc("GET /todos", a.list)
	mux.HandleFunc("GET /todos/{id}", a.show)
	mux.HandleFunc("PUT /todos/{id}/done", a.finish)
	mux.HandleFunc("DELETE /todos/{id}", a.remove)
	return mux
}

func writeJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	json.NewEncoder(w).Encode(v)
}

func writeError(w http.ResponseWriter, status int, msg string) {
	writeJSON(w, status, map[string]string{"error": msg})
}

func (a *api) create(w http.ResponseWriter, r *http.Request) {
	var in struct {
		Title string `json:"title"`
	}
	if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, 1<<20)).Decode(&in); err != nil {
		writeError(w, http.StatusBadRequest, "invalid JSON")
		return
	}
	in.Title = strings.TrimSpace(in.Title)
	if in.Title == "" {
		writeError(w, http.StatusBadRequest, "title is required")
		return
	}
	a.mu.Lock()
	a.last++
	todo := Todo{ID: a.last, Title: in.Title}
	a.todos[todo.ID] = todo
	a.mu.Unlock()
	writeJSON(w, http.StatusCreated, todo)
}

func (a *api) list(w http.ResponseWriter, r *http.Request) {
	a.mu.Lock()
	out := slices.AppendSeq([]Todo{}, maps.Values(a.todos))
	a.mu.Unlock()
	slices.SortFunc(out, func(x, y Todo) int { return cmp.Compare(x.ID, y.ID) })
	writeJSON(w, http.StatusOK, out)
}

// find reads {id} and looks the todo up. The caller holds the lock.
func (a *api) find(r *http.Request) (Todo, bool) {
	id, err := strconv.Atoi(r.PathValue("id"))
	if err != nil {
		return Todo{}, false
	}
	t, ok := a.todos[id]
	return t, ok
}

func (a *api) show(w http.ResponseWriter, r *http.Request) {
	a.mu.Lock()
	t, ok := a.find(r)
	a.mu.Unlock()
	if !ok {
		writeError(w, http.StatusNotFound, "no such todo")
		return
	}
	writeJSON(w, http.StatusOK, t)
}

func (a *api) finish(w http.ResponseWriter, r *http.Request) {
	a.mu.Lock()
	t, ok := a.find(r)
	if ok {
		t.Done = true
		a.todos[t.ID] = t
	}
	a.mu.Unlock()
	if !ok {
		writeError(w, http.StatusNotFound, "no such todo")
		return
	}
	writeJSON(w, http.StatusOK, t)
}

func (a *api) remove(w http.ResponseWriter, r *http.Request) {
	a.mu.Lock()
	t, ok := a.find(r)
	delete(a.todos, t.ID)
	a.mu.Unlock()
	if !ok {
		writeError(w, http.StatusNotFound, "no such todo")
		return
	}
	w.WriteHeader(http.StatusNoContent)
}
