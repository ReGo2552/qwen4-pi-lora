package main

import (
	"encoding/json"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestNullIsNotOmitted(t *testing.T) {
	s := makeService()
	s.ServeHTTP(httptest.NewRecorder(), httptest.NewRequest("POST", "/api/edition", strings.NewReader("{\"gauge\":null}")))
	w := httptest.NewRecorder()
	s.ServeHTTP(w, httptest.NewRequest("GET", "/api/edition", nil))
	var got map[string]json.RawMessage
	json.Unmarshal(w.Body.Bytes(), &got)
	if string(got["gauge"]) != "null" {
		t.Fatalf("null missing after save: %s", w.Body.String())
	}
}
