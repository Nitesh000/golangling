// open_profiler: Bug hunt: the open profiler
//
// A profile of the running program is priceless when production is slow:
//
//	go tool pprof http://localhost:6060/debug/pprof/profile?seconds=10
//	go tool pprof http://localhost:6060/debug/pprof/heap
//
// It also shows the inner workings of your program to everybody who can reach
// it. This shop serves its profiler to the whole internet, although nobody
// wrote a line of code to do so.
//
// YOUR TASK: the public handler must know nothing about /debug, and Admin,
// which listens on an internal port, must offer all of it.
//
// Check it:  go run . check open_profiler
// Stuck?     go run . hint open_profiler

package openprofiler

import (
	"fmt"
	"net/http"
	_ "net/http/pprof"
)

// Public is the handler for customers.
func Public() http.Handler {
	http.HandleFunc("GET /{$}", shop)
	return http.DefaultServeMux
}

// Admin is the handler for the internal port.
func Admin() http.Handler {
	// TODO
	return http.NewServeMux()
}

func shop(w http.ResponseWriter, _ *http.Request) { fmt.Fprintln(w, "Carrots, 2 for 1!") }
