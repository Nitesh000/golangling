// chi1: chi: small and idiomatic
//
// chi is a router that adds comfort to net/http without replacing it.
//
// YOUR TASK: write the middleware and register the routes.
//
//	GET    /articles/         "all articles"
//	GET    /articles/{slug}   "article <slug>"
//	DELETE /admin/articles/{slug}   "deleted <slug>"
//
// Everything below /admin needs the header X-Admin-Key with the right key,
// otherwise the answer is 401.
//
// Check it:  go run . check chi1
// Stuck?     go run . hint chi1

package chi1

import "net/http"

func NewRouter(adminKey string) http.Handler {
	// TODO: use chi.NewRouter
	return http.NotFoundHandler()
}

func RequireKey(key string) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		// TODO
		return next
	}
}
