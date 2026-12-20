package objtextureseams

import (
	"net/http/httptest"
	"net/url"
	"strconv"
	"strings"
	"testing"
)

func TestPostInspector(t *testing.T) {
	r := httptest.NewRequest("POST", "/inspect", strings.NewReader("v 1 1 1\nv 2 2 2\nvt 0 0\nvt 0 0\nvt 1 1\nf 1/-1 2/1 1/2"))
	w := httptest.NewRecorder()
	Handler().ServeHTTP(w, r)
	if w.Code != 200 {
		t.Fatalf("post status: %d", w.Code)
	}
	if got := w.Body.String(); got != "1:2,3" {
		t.Errorf("POST body: %q", got)
	}
	if got := w.Header().Get("Content-Length"); got != strconv.Itoa(len("1:2,3")) {
		t.Errorf("POST length: %s", got)
	}
}
func TestHeadInspector(t *testing.T) {
	path := "/inspect?" + url.Values{"doc": []string{"v 1 1 1\nv 2 2 2\nvt 0 0\nvt 0 0\nvt 1 1\nf 1/-1 2/1 1/2"}}.Encode()
	r := httptest.NewRequest("HEAD", path, nil)
	w := httptest.NewRecorder()
	Handler().ServeHTTP(w, r)
	if w.Code != 200 || w.Body.Len() != 0 {
		t.Fatalf("HEAD: %d, %d bytes", w.Code, w.Body.Len())
	}
	if w.Header().Get("Content-Length") != strconv.Itoa(len("1:2,3")) {
		t.Fatal("HEAD length differs from GET")
	}
}
func TestRejectedDocument(t *testing.T) {
	r := httptest.NewRequest("POST", "/inspect", strings.NewReader("v 1 1 1\nv 2 2 2\nvt 0 0\nvt 0 0\nvt 1 1\nf 1/4 1/1 2/1"))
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
