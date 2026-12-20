package main

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"
)

func queryForCheck(t *testing.T, h http.Handler, input string) string {
	t.Helper()
	u := "/api/crossed-ribbons?" + url.Values{"sheet": {input}}.Encode()
	req := httptest.NewRequest("GET", u, nil)
	w := httptest.NewRecorder()
	h.ServeHTTP(w, req)
	if w.Code != 200 {
		t.Fatalf("request for %q: HTTP %d", input, w.Code)
	}
	if !strings.HasPrefix(w.Header().Get("Content-Type"), "application/json") {
		t.Fatal("wrong response MIME")
	}
	var packet map[string]string
	if err := json.Unmarshal(w.Body.Bytes(), &packet); err != nil {
		t.Fatal(err)
	}
	got, ok := packet["result"]
	if !ok {
		t.Fatal("missing result field")
	}
	return got
}
func TestCrossedRibbonsHTTP(t *testing.T) {
	h := makeService()
	for _, tc := range [][2]string{
		{"one two three\none two three", "0"},
		{"x y\ny x", "1"},
		{"a b\na a", "invalid"},
		{"a a\na a", "invalid"},
	} {
		tc := tc
		t.Run(tc[0], func(t *testing.T) {
			t.Parallel()
			got := queryForCheck(t, h, tc[0])
			if got != tc[1] {
				t.Fatalf("source %q -> %q, want %q", tc[0], got, tc[1])
			}
		})
	}
}
