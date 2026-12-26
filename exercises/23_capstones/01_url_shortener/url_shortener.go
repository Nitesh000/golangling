// url_shortener: URL shortener
//
// Capstone 1, and the classic of system design interviews.
//
//	POST /shorten            {"url":"https://go.dev"}  -> 201 {"code":"1"}
//	                         the same URL again        -> 200 with the same code
//	                         not an http(s) URL        -> 400
//	GET  /{code}             -> 302 to the URL, or 404
//	GET  /{code}/stats       -> 200 {"url":"https://go.dev","hits":3}, or 404
//
// Codes are the numbers 1, 2, 3, ... written in base 62 with the digits
// 0-9, a-z, A-Z.
//
// YOUR TASK: build it, in the structure you like.
//
// Check it:  go run . check url_shortener
// Stuck?     go run . hint url_shortener

package urlshortener

import "net/http"

// Encode writes n in base 62: Encode(61) is "Z", Encode(62) is "10".
func Encode(n uint64) string {
	// TODO
	return ""
}

func NewHandler() http.Handler {
	// TODO
	return http.NotFoundHandler()
}
