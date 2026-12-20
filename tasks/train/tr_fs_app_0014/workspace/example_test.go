package main

import (
	"net/http/httptest"
	"strings"
	"testing"
)

func TestVellumFrame(t *testing.T) {
	w := httptest.NewRecorder()
	makeService().ServeHTTP(w, httptest.NewRequest("GET", "/frames/vellum?ticket=3", nil))
	if w.Code != 200 || !strings.Contains(w.Body.String(), "<h2 id=\"sheet\">Калька</h2>") {
		t.Fatalf("vellum response: %d %s", w.Code, w.Body.String())
	}
}
