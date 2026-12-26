// http_handler: Hello, web (one possible solution)

package httphandler

import (
	"encoding/json"
	"net/http"
	"strconv"
)

func Square(w http.ResponseWriter, r *http.Request) {
	n, err := strconv.Atoi(r.URL.Query().Get("n"))
	if err != nil {
		http.Error(w, "n must be a whole number", http.StatusBadRequest)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]int{"n": n, "square": n * n})
}
