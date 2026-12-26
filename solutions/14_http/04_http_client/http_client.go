// http_client: Calling other services (one possible solution)

package httpclient

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/url"
)

type Client struct {
	base string
	http *http.Client
}

func New(base string, h *http.Client) *Client { return &Client{base: base, http: h} }

// Temperature asks GET {base}/weather?city=... which answers {"temp": 21.5}.
func (c *Client) Temperature(ctx context.Context, city string) (float64, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, c.base+"/weather?city="+url.QueryEscape(city), nil)
	if err != nil {
		return 0, err
	}
	resp, err := c.http.Do(req)
	if err != nil {
		return 0, err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return 0, fmt.Errorf("weather service answered %s", resp.Status)
	}
	var out struct {
		Temp float64 `json:"temp"`
	}
	err = json.NewDecoder(resp.Body).Decode(&out)
	return out.Temp, err
}
