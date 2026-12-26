// api_versions: Two versions, one truth
//
// Once somebody uses your API, you can't simply rename a field. Adding one is fine,
// removing or changing one breaks programs you have never heard of. So you offer a
// new version next to the old one, for a while, and announce when that ends.
//
// Both versions show the same data. Only the outermost layer differs.
//
//	GET /v1/users/7   {"id":7,"name":"Ada Lovelace"}
//	GET /v2/users/7   {"id":"7","name":{"first":"Ada","last":"Lovelace"}}
//
// YOUR TASK: write API. Answers of v1 have these headers:
//
//	Sunset: <the time in http.TimeFormat>
//	Link: </v2/users/7>; rel="successor-version"
//
// Check it:  go run . check api_versions
// Stuck?     go run . hint api_versions

package apiversions

import (
	"net/http"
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
	// TODO
	return http.NewServeMux()
}
