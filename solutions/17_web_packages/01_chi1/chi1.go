// chi1: chi: small and idiomatic (one possible solution)

package chi1

import (
	"crypto/subtle"
	"fmt"
	"net/http"

	"github.com/go-chi/chi/v5"
)

func NewRouter(adminKey string) http.Handler {
	r := chi.NewRouter()
	r.Route("/articles", func(r chi.Router) {
		r.Get("/", func(w http.ResponseWriter, _ *http.Request) {
			fmt.Fprint(w, "all articles")
		})
		r.Get("/{slug}", func(w http.ResponseWriter, req *http.Request) {
			fmt.Fprint(w, "article ", chi.URLParam(req, "slug"))
		})
	})
	r.Route("/admin", func(r chi.Router) {
		r.Use(RequireKey(adminKey))
		r.Delete("/articles/{slug}", func(w http.ResponseWriter, req *http.Request) {
			fmt.Fprint(w, "deleted ", chi.URLParam(req, "slug"))
		})
	})
	return r
}

func RequireKey(key string) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			// A comparison in constant time doesn't reveal how much of a guess
			// was right.
			got := []byte(r.Header.Get("X-Admin-Key"))
			if subtle.ConstantTimeCompare(got, []byte(key)) != 1 {
				http.Error(w, "unauthorized", http.StatusUnauthorized)
				return
			}
			next.ServeHTTP(w, r)
		})
	}
}
