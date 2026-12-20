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
		{"tie", "GET", "/greeting", "", map[string]string{"Accept-Language": "RU-ru;q=0.8, de;q=0.8"}, 200, "Добро пожаловать!\n", map[string]string{"Content-Language": "ru"}},
		{"weights", "GET", "/greeting", "", map[string]string{"Accept-Language": "de;q=0.2,en-US;q=0.7,ru;q=0.9"}, 200, "Добро пожаловать!\n", map[string]string{}},
		{"ignored", "GET", "/greeting", "", map[string]string{"Accept-Language": "*,ru;q=0,fr,de;q=oops"}, 200, "Welcome!\n", map[string]string{}},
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
