// rest_api: Checkpoint: a to-do API
//
// Checkpoint! A complete little REST service, tested over real HTTP.
//
//	POST   /todos        {"title":"Learn Go"}  -> 201 {"id":1,"title":"Learn Go","done":false}
//	GET    /todos        -> 200, a list ordered by id ([] when empty, not null)
//	GET    /todos/{id}   -> 200 or 404
//	PUT    /todos/{id}/done  -> 200 with the changed todo, or 404
//	DELETE /todos/{id}   -> 204 or 404
//
// Errors look like {"error":"..."}. Broken JSON or a blank title give 400. An
// id that isn't a number is just another id that doesn't exist: 404. All JSON
// answers carry Content-Type application/json.
//
// YOUR TASK: build it.
//
// Check it:  go run . check rest_api
// Stuck?     go run . hint rest_api

package restapi

import "net/http"

type Todo struct {
	ID    int    `json:"id"`
	Title string `json:"title"`
	Done  bool   `json:"done"`
}

func NewAPI() http.Handler {
	mux := http.NewServeMux()
	// TODO
	return mux
}
