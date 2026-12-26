// http_handler: Hello, web
//
// Every web server in Go comes down to functions like this one:
//
//	func Hello(w http.ResponseWriter, r *http.Request) {
//		fmt.Fprintln(w, "hi")
//	}
//
// YOUR TASK: write Square, which answers GET /square?n=7 with the JSON
//
//	{"n":7,"square":49}
//
// and Content-Type application/json. If n is missing or not a number, answer
// with status 400 and any message. (The tests call the handler directly with
// httptest, without starting a server.)
//
// Check it:  go run . check http_handler
// Stuck?     go run . hint http_handler

package httphandler

import "net/http"

func Square(w http.ResponseWriter, r *http.Request) {
	// TODO
}
