// url_shortener: URL shortener (one possible solution)

package urlshortener

import (
	"encoding/json"
	"net/http"
	"net/url"
	"slices"
	"sync"
)

const digits = "0123456789abcdefghijklmnopqrstuvwxyzABCDEFGHIJKLMNOPQRSTUVWXYZ"

// Encode writes n in base 62: Encode(61) is "Z", Encode(62) is "10".
func Encode(n uint64) string {
	if n == 0 {
		return "0"
	}
	var out []byte
	for ; n > 0; n /= 62 {
		out = append(out, digits[n%62])
	}
	slices.Reverse(out)
	return string(out)
}

type link struct {
	URL  string `json:"url"`
	Hits int    `json:"hits"`
}

type store struct {
	mu     sync.Mutex
	last   uint64
	byCode map[string]*link
	byURL  map[string]string
}

func (s *store) add(target string) (code string, created bool) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if code, ok := s.byURL[target]; ok {
		return code, false
	}
	s.last++
	code = Encode(s.last)
	s.byCode[code] = &link{URL: target}
	s.byURL[target] = code
	return code, true
}

// get returns a copy of the link. With hit, it counts a visit.
func (s *store) get(code string, hit bool) (link, bool) {
	s.mu.Lock()
	defer s.mu.Unlock()
	l, ok := s.byCode[code]
	if !ok {
		return link{}, false
	}
	if hit {
		l.Hits++
	}
	return *l, true
}

func NewHandler() http.Handler {
	s := &store{byCode: map[string]*link{}, byURL: map[string]string{}}
	mux := http.NewServeMux()
	mux.HandleFunc("POST /shorten", s.shorten)
	mux.HandleFunc("GET /{code}", func(w http.ResponseWriter, r *http.Request) {
		l, ok := s.get(r.PathValue("code"), true)
		if !ok {
			http.NotFound(w, r)
			return
		}
		http.Redirect(w, r, l.URL, http.StatusFound)
	})
	mux.HandleFunc("GET /{code}/stats", func(w http.ResponseWriter, r *http.Request) {
		l, ok := s.get(r.PathValue("code"), false)
		if !ok {
			http.NotFound(w, r)
			return
		}
		writeJSON(w, http.StatusOK, l)
	})
	return mux
}

func (s *store) shorten(w http.ResponseWriter, r *http.Request) {
	var in struct {
		URL string `json:"url"`
	}
	if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, 1<<16)).Decode(&in); err != nil {
		http.Error(w, "invalid JSON", http.StatusBadRequest)
		return
	}
	u, err := url.Parse(in.URL)
	if err != nil || u.Scheme != "http" && u.Scheme != "https" || u.Host == "" {
		http.Error(w, "not a web address", http.StatusBadRequest)
		return
	}
	code, created := s.add(in.URL)
	status := http.StatusOK
	if created {
		status = http.StatusCreated
	}
	writeJSON(w, status, map[string]string{"code": code})
}

func writeJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	json.NewEncoder(w).Encode(v)
}
