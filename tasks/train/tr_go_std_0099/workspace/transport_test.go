package pedalcapture

import (
	"net/http/httptest"
	"net/url"
	"strconv"
	"strings"
	"testing"
)

func TestPostInspector(t *testing.T) {
	r := httptest.NewRequest("POST", "/inspect", strings.NewReader("0 on 60\n1 down\n2 on 62\n2 down\n3 off 62\n4 off 60\n6 up"))
	w := httptest.NewRecorder()
	Handler().ServeHTTP(w, r)
	if w.Code != 200 {
		t.Fatalf("post status: %d", w.Code)
	}
	if got := w.Body.String(); got != "62:2-3 60:0-6" {
		t.Errorf("POST body: %q", got)
	}
	if got := w.Header().Get("Content-Length"); got != strconv.Itoa(len("62:2-3 60:0-6")) {
		t.Errorf("POST length: %s", got)
	}
}
func TestHeadInspector(t *testing.T) {
	path := "/inspect?" + url.Values{"doc": []string{"0 on 60\n1 down\n2 on 62\n2 down\n3 off 62\n4 off 60\n6 up"}}.Encode()
	r := httptest.NewRequest("HEAD", path, nil)
	w := httptest.NewRecorder()
	Handler().ServeHTTP(w, r)
	if w.Code != 200 || w.Body.Len() != 0 {
		t.Fatalf("HEAD: %d, %d bytes", w.Code, w.Body.Len())
	}
	if w.Header().Get("Content-Length") != strconv.Itoa(len("62:2-3 60:0-6")) {
		t.Fatal("HEAD length differs from GET")
	}
}
func TestRejectedDocument(t *testing.T) {
	r := httptest.NewRequest("POST", "/inspect", strings.NewReader("2 down\n1 up"))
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
