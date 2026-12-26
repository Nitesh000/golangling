// open_profiler: Bug hunt: the open profiler (one possible solution)

package openprofiler

import (
	"fmt"
	"net/http"
	"net/http/pprof"
)

// Public is the handler for customers.
func Public() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /{$}", shop)
	return mux
}

// Admin is the handler for the internal port.
func Admin() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("/debug/pprof/", pprof.Index)
	mux.HandleFunc("/debug/pprof/cmdline", pprof.Cmdline)
	mux.HandleFunc("/debug/pprof/profile", pprof.Profile)
	mux.HandleFunc("/debug/pprof/symbol", pprof.Symbol)
	mux.HandleFunc("/debug/pprof/trace", pprof.Trace)
	return mux
}

func shop(w http.ResponseWriter, _ *http.Request) { fmt.Fprintln(w, "Carrots, 2 for 1!") }
