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
		{"exact", "GET", "/events", "", map[string]string{"Last-Event-ID": "10"}, 200, "id: 12\ndata: done\n\n", map[string]string{"Content-Type": "text/event-stream"}},
		{"latest", "GET", "/events", "", map[string]string{"Last-Event-ID": "12"}, 200, "", map[string]string{"Content-Type": "text/event-stream"}},
		{"gap", "GET", "/events", "", map[string]string{"Last-Event-ID": "5"}, 200, "id: 10\ndata: packing\ndata: line B\n\nid: 12\ndata: done\n\n", map[string]string{}},
		{"invalid", "GET", "/events", "", map[string]string{"Last-Event-ID": "-3"}, 400, "bad event id\n", map[string]string{}},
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
