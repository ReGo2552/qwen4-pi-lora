package main

import (
	"io"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestHoldoutHTTP(t *testing.T) {
	for _, tc := range []struct {
		name, method, url, payload string
		headers                    map[string]string
		status                     int
		body                       string
		wantHead                   map[string]string
	}{
		{"middle", "GET", "/tracks?artist=lime&after=A1&limit=1", "", map[string]string{}, 200, "C2\n", map[string]string{"X-Next-Cursor": "C2"}},
		{"at end", "GET", "/tracks?artist=lime&after=F5", "", map[string]string{}, 200, "", map[string]string{"X-Next-Cursor": ""}},
		{"unrelated", "GET", "/tracks?artist=lime&after=B9", "", map[string]string{}, 400, "invalid query\n", map[string]string{}},
		{"bad limit", "GET", "/tracks?limit=0", "", map[string]string{}, 400, "invalid query\n", map[string]string{}},
		{"empty", "GET", "/tracks?artist=z", "", map[string]string{}, 200, "", map[string]string{}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			req := httptest.NewRequest(tc.method, tc.url, strings.NewReader(tc.payload))
			for k, v := range tc.headers {
				req.Header.Set(k, v)
			}
			rr := httptest.NewRecorder()
			NewHandler().ServeHTTP(rr, req)
			resp := rr.Result()
			defer resp.Body.Close()
			content, e := io.ReadAll(resp.Body)
			if e != nil {
				t.Fatal(e)
			}
			if resp.StatusCode != tc.status {
				t.Errorf("status: %d != %d (body %q)", resp.StatusCode, tc.status, content)
			}
			if string(content) != tc.body {
				t.Errorf("body: %q != %q", content, tc.body)
			}
			for k, v := range tc.wantHead {
				if val := resp.Header.Get(k); val != v {
					t.Errorf("%s: %q != %q", k, val, v)
				}
			}
		})
	}
}
