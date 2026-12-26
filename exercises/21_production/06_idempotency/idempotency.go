// idempotency: Pay only once
//
// The client pays, the connection breaks, the client tries again. Paid twice?
// Payment providers solve this with a key that the client sends along: the
// same key never has an effect twice.
//
// YOUR TASK: write the middleware.
//
//   - without the header Idempotency-Key, requests simply pass through
//   - the first request with a key runs; its status and body are remembered
//   - later ones with the same key and body get the remembered answer, and
//     the extra header Idempotent-Replay: true
//   - duplicates that arrive while the first is still running wait for it
//   - the same key with another body is a mistake: status 422
//   - answers with status 500 or higher are not remembered
//
// Check it:  go run . check idempotency
// Stuck?     go run . hint idempotency

package idempotency

import "net/http"

func Middleware(next http.Handler) http.Handler {
	// TODO
	return next
}
