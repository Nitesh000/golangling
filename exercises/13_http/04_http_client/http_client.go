// http_client: Calling other services
//
// This client works on the developer's machine and brings down production.
//
// YOUR TASK: find and fix the four problems:
//  1. it ignores ctx and the timeout of c.http
//  2. it treats error pages as if they were data
//  3. it never closes the response
//  4. it breaks for cities with spaces or & in their name
//
// Check it:  go run . check http_client
// Stuck?     go run . hint http_client

package httpclient

import (
	"context"
	"encoding/json"
	"net/http"
)

type Client struct {
	base string
	http *http.Client
}

func New(base string, h *http.Client) *Client { return &Client{base: base, http: h} }

// Temperature asks GET {base}/weather?city=... which answers {"temp": 21.5}.
func (c *Client) Temperature(ctx context.Context, city string) (float64, error) {
	resp, err := http.Get(c.base + "/weather?city=" + city)
	if err != nil {
		return 0, err
	}
	var out struct {
		Temp float64 `json:"temp"`
	}
	err = json.NewDecoder(resp.Body).Decode(&out)
	return out.Temp, err
}
