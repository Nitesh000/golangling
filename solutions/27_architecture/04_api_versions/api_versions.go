// api_versions: Two versions, one truth (one possible solution)

package apiversions

import (
	"encoding/json"
	"fmt"
	"net/http"
	"strconv"
	"time"
)

// User is what the program works with. It must not appear in the API directly.
type User struct {
	ID          int
	First, Last string
}

// API serves both versions. An unknown or invalid id is a 404. sunset is the day
// on which v1 will be switched off.
func API(find func(id int) (User, bool), sunset time.Time) http.Handler {
	user := func(show func(http.ResponseWriter, User) any) http.HandlerFunc {
		return func(w http.ResponseWriter, r *http.Request) {
			id, err := strconv.Atoi(r.PathValue("id"))
			u, ok := find(id)
			if err != nil || !ok {
				http.Error(w, "no such user", http.StatusNotFound)
				return
			}
			w.Header().Set("Content-Type", "application/json")
			json.NewEncoder(w).Encode(show(w, u))
		}
	}
	mux := http.NewServeMux()
	mux.HandleFunc("GET /v1/users/{id}", user(func(w http.ResponseWriter, u User) any {
		w.Header().Set("Sunset", sunset.UTC().Format(http.TimeFormat))
		w.Header().Set("Link", fmt.Sprintf(`</v2/users/%d>; rel="successor-version"`, u.ID))
		return userV1{u.ID, u.First + " " + u.Last}
	}))
	mux.HandleFunc("GET /v2/users/{id}", user(func(_ http.ResponseWriter, u User) any {
		return userV2{strconv.Itoa(u.ID), nameV2{u.First, u.Last}}
	}))
	return mux
}

type userV1 struct {
	ID   int    `json:"id"`
	Name string `json:"name"`
}

type nameV2 struct {
	First string `json:"first"`
	Last  string `json:"last"`
}

type userV2 struct {
	ID   string `json:"id"`
	Name nameV2 `json:"name"`
}
