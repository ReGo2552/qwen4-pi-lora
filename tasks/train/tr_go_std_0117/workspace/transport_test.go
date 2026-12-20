package ldrawhierarchy

import (
	"net/http/httptest"
	"net/url"
	"strconv"
	"strings"
	"testing"
)

func TestPostInspector(t *testing.T) {
	r := httptest.NewRequest("POST", "/inspect", strings.NewReader("MODEL main\nUSE a 2 3 1\nEND\nMODEL a\nUSE b 1 0 3\nEND\nMODEL b\nDOT red 2 1\nEND\nSHOW main"))
	w := httptest.NewRecorder()
	Handler().ServeHTTP(w, r)
	if w.Code != 200 {
		t.Fatalf("post status: %d", w.Code)
	}
	if got := w.Body.String(); got != "red@4,5" {
		t.Errorf("POST body: %q", got)
	}
	if got := w.Header().Get("Content-Length"); got != strconv.Itoa(len("red@4,5")) {
		t.Errorf("POST length: %s", got)
	}
}
func TestHeadInspector(t *testing.T) {
	path := "/inspect?" + url.Values{"doc": []string{"MODEL main\nUSE a 2 3 1\nEND\nMODEL a\nUSE b 1 0 3\nEND\nMODEL b\nDOT red 2 1\nEND\nSHOW main"}}.Encode()
	r := httptest.NewRequest("HEAD", path, nil)
	w := httptest.NewRecorder()
	Handler().ServeHTTP(w, r)
	if w.Code != 200 || w.Body.Len() != 0 {
		t.Fatalf("HEAD: %d, %d bytes", w.Code, w.Body.Len())
	}
	if w.Header().Get("Content-Length") != strconv.Itoa(len("red@4,5")) {
		t.Fatal("HEAD length differs from GET")
	}
}
func TestRejectedDocument(t *testing.T) {
	r := httptest.NewRequest("POST", "/inspect", strings.NewReader("MODEL a\nUSE a 0 0 0\nEND\nSHOW a"))
	w := httptest.NewRecorder()
	Handler().ServeHTTP(w, r)
	if w.Code != 422 || w.Body.Len() != 0 {
		t.Errorf("bad document: %d %q", w.Code, w.Body.String())
	}
}
func TestWrongRouteAndVerb(t *testing.T) {
	for _, c := range []struct {
		method, path string
		code         int
	}{
		{"GET", "/inspect", 400}, {"GET", "/inspect?doc=x&doc=y", 400}, {"GET", "/other", 404}, {"DELETE", "/inspect", 405},
	} {
		r := httptest.NewRequest(c.method, c.path, nil)
		w := httptest.NewRecorder()
		Handler().ServeHTTP(w, r)
		if got := w.Code; got != c.code {
			t.Errorf("%s %s: got %d want %d", c.method, c.path, got, c.code)
		}
	}
}
