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
		{"later weak", "GET", "/bulletin", "", map[string]string{"If-None-Match": "\"edition-2\", W/\"edition-8\""}, 304, "", map[string]string{"ETag": "\"edition-8\""}},
		{"head matches", "HEAD", "/bulletin", "", map[string]string{"If-None-Match": "*"}, 304, "", map[string]string{"ETag": "\"edition-8\""}},
		{"head mismatch", "HEAD", "/bulletin", "", map[string]string{"If-None-Match": "\"edition-7\""}, 200, "", map[string]string{"ETag": "\"edition-8\""}},
		{"no prefix equivalence", "GET", "/bulletin", "", map[string]string{"If-None-Match": "\"edition-80\""}, 200, "platform 4: on time\n", map[string]string{}},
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
func TestHoldoutRepeatedHeader(t *testing.T) {
	req := httptest.NewRequest("GET", "/bulletin", nil)
	req.Header.Add("If-None-Match", "\"old,edition\"")
	req.Header.Add("If-None-Match", "W/\"edition-8\"")
	w := httptest.NewRecorder()
	NewHandler().ServeHTTP(w, req)
	if w.Code != 304 || w.Body.Len() != 0 {
		t.Fatalf("repeated field: %d %q", w.Code, w.Body.String())
	}
	req = httptest.NewRequest("GET", "/bulletin", nil)
	req.Header.Set("If-None-Match", "\"batch,*,later\"")
	w = httptest.NewRecorder()
	NewHandler().ServeHTTP(w, req)
	if w.Code != 200 {
		t.Errorf("commas in quoted tag: %d", w.Code)
	}
}
