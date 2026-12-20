package main

import (
	"net/http/httptest"
	"strings"
	"testing"
)

func TestLocalFrames(t *testing.T) {
	h := makeService()
	for _, tc := range []struct {
		path, title string
		status      int
	}{{"linen", "Лён", 200}, {"vellum", "Калька", 200}, {"missing", "", 404}} {
		w := httptest.NewRecorder()
		h.ServeHTTP(w, httptest.NewRequest("GET", "/frames/"+tc.path+"?ticket=22", nil))
		if w.Code != tc.status {
			t.Fatalf("HTTP %d for %s", w.Code, tc.path)
		}
		if w.Code == 200 {
			html := w.Body.String()
			if !strings.HasPrefix(w.Header().Get("Content-Type"), "text/html") || !strings.Contains(html, "id=\"sheet\">"+tc.title) {
				t.Fatalf("incomplete frame for %s: %s", tc.path, html)
			}
		}
	}
}
