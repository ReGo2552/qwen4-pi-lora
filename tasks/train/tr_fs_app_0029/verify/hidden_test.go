package main

import (
	"encoding/json"
	"net/http/httptest"
	"reflect"
	"strings"
	"testing"
)

func TestReplacingEditions(t *testing.T) {
	h := makeService()
	read := func(want string) {
		w := httptest.NewRecorder()
		h.ServeHTTP(w, httptest.NewRequest("GET", "/api/edition", nil))
		var a, b map[string]any
		if json.Unmarshal(w.Body.Bytes(), &a) != nil || json.Unmarshal([]byte(want), &b) != nil || !reflect.DeepEqual(a, b) {
			t.Fatalf("GET = %s want %s", w.Body.String(), want)
		}
	}
	read("{}")
	for _, tc := range []struct {
		body, want string
		code       int
	}{{"{\"gauge\":0}", "{\"gauge\":0}", 200}, {"{\"gauge\":null}", "{\"gauge\":null}", 200}, {"{\"gauge\":-1}", "{\"gauge\":null}", 400}, {"{}", "{}", 200}, {"{\"gauge\":100}", "{\"gauge\":100}", 200}, {"{\"gauge\":false}", "{\"gauge\":100}", 400}} {
		w := httptest.NewRecorder()
		h.ServeHTTP(w, httptest.NewRequest("POST", "/api/edition", strings.NewReader(tc.body)))
		if w.Code != tc.code {
			t.Fatal(tc.body, w.Code)
		}
		read(tc.want)
	}
}
