// http_routing: Who handles what?
//
// The router of the standard library understands methods and wildcards:
//
//	mux.HandleFunc("GET /users/{id}", showUser)
//
// YOUR TASK: register four routes. They answer with plain text:
//
//	GET    /books             all books
//	GET    /books/{id}        book <id>
//	GET    /books/latest      latest book
//	DELETE /books/{id}        status 204, no body
//	GET    /files/{path...}   file <path>
//
// Check it:  go run . check http_routing
// Stuck?     go run . hint http_routing

package httprouting

import "net/http"

func Routes() http.Handler {
	mux := http.NewServeMux()
	// TODO
	return mux
}
