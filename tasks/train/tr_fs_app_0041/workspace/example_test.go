package main

import (
	"encoding/json"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestSiblingReset(t *testing.T) {
	h := makeService()
	for _, v := range [][2]string{{"left", "{\"set\":4}"}, {"right", "{\"reset\":true}"}} {
		h.ServeHTTP(httptest.NewRecorder(), httptest.NewRequest("POST", "/api/desk/"+v[0], strings.NewReader(v[1])))
	}
	w := httptest.NewRecorder()
	h.ServeHTTP(w, httptest.NewRequest("GET", "/api/desk/left", nil))
	var x struct{ Value int }
	json.Unmarshal(w.Body.Bytes(), &x)
	if x.Value != 4 {
		t.Fatalf("right reset changed left: %s", w.Body.String())
	}
}
