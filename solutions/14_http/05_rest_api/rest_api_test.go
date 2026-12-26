package restapi

import (
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"
)

func start(t *testing.T) func(method, path, body string) (int, string, string) {
	srv := httptest.NewServer(NewAPI())
	t.Cleanup(srv.Close)
	return func(method, path, body string) (int, string, string) {
		req, _ := http.NewRequest(method, srv.URL+path, strings.NewReader(body))
		resp, err := srv.Client().Do(req)
		if err != nil {
			t.Errorf("%s %s: %v", method, path, err)
			return 0, "", ""
		}
		defer resp.Body.Close()
		data, _ := io.ReadAll(resp.Body)
		return resp.StatusCode, strings.TrimSpace(string(data)), resp.Header.Get("Content-Type")
	}
}

func TestLifecycle(t *testing.T) {
	call := start(t)
	steps := []struct {
		method, path, body string
		code               int
		want               string
	}{
		{"GET", "/todos", "", 200, `[]`},
		{"POST", "/todos", `{"title":"Learn Go"}`, 201, `{"id":1,"title":"Learn Go","done":false}`},
		{"POST", "/todos", `{"title":"  Sleep "}`, 201, `{"id":2,"title":"Sleep","done":false}`},
		{"PUT", "/todos/1/done", "", 200, `{"id":1,"title":"Learn Go","done":true}`},
		{"GET", "/todos/1", "", 200, `{"id":1,"title":"Learn Go","done":true}`},
		{"DELETE", "/todos/2", "", 204, ``},
		{"GET", "/todos", "", 200, `[{"id":1,"title":"Learn Go","done":true}]`},
		{"POST", "/todos", `{"title":"New"}`, 201, `{"id":3,"title":"New","done":false}`},
	}
	for _, s := range steps {
		code, got, ct := call(s.method, s.path, s.body)
		if code != s.code || got != s.want {
			t.Fatalf("%s %s\n got %d %s\nwant %d %s", s.method, s.path, code, got, s.code, s.want)
		}
		if got != "" && ct != "application/json" {
			t.Errorf("%s %s: Content-Type = %q, want application/json", s.method, s.path, ct)
		}
	}
}

func TestErrors(t *testing.T) {
	call := start(t)
	for _, s := range []struct {
		method, path, body string
		code               int
	}{
		{"POST", "/todos", `{"title":`, 400},
		{"POST", "/todos", `{"title":"   "}`, 400},
		{"GET", "/todos/9", "", 404},
		{"GET", "/todos/abc", "", 404},
		{"PUT", "/todos/9/done", "", 404},
		{"DELETE", "/todos/9", "", 404},
	} {
		code, got, _ := call(s.method, s.path, s.body)
		if code != s.code || !strings.Contains(got, `"error"`) {
			t.Errorf("%s %s %s: got %d %s, want %d and {\"error\":...}", s.method, s.path, s.body, code, got, s.code)
		}
	}
}

func TestConcurrentCreates(t *testing.T) {
	call := start(t)
	var wg sync.WaitGroup
	for i := range 50 {
		wg.Go(func() { call("POST", "/todos", fmt.Sprintf(`{"title":"t%d"}`, i)) })
	}
	wg.Wait()
	if _, got, _ := call("GET", "/todos", ""); strings.Count(got, `"id"`) != 50 {
		t.Errorf("after 50 simultaneous POSTs the list has %d entries", strings.Count(got, `"id"`))
	}
}
