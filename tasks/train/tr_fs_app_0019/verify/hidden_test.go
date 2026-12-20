package main

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"reflect"
	"strings"
	"testing"
)

func TestStableCatalogIdentity(t *testing.T) {
	h := makeService()
	type C struct{ ID, Title string }
	call := func(method, path, body string) []C {
		w := httptest.NewRecorder()
		h.ServeHTTP(w, httptest.NewRequest(method, path, strings.NewReader(body)))
		if w.Code != http.StatusOK {
			t.Fatal(w.Code)
		}
		var a []C
		if err := json.Unmarshal(w.Body.Bytes(), &a); err != nil {
			t.Fatal(err)
		}
		return a
	}
	if got := call("GET", "/api/cards", ""); !reflect.DeepEqual(got, []C{{"c2", "Amber"}, {"c5", "Amber"}, {"c8", "Linen"}}) {
		t.Fatal(got)
	}
	for _, tc := range []struct {
		id, title string
		want      []C
	}{{"c5", "Zinc", []C{{"c2", "Amber"}, {"c8", "Linen"}, {"c5", "Zinc"}}}, {"c8", "Amber", []C{{"c2", "Amber"}, {"c8", "Amber"}, {"c5", "Zinc"}}}, {"c2", "Wax", []C{{"c8", "Amber"}, {"c2", "Wax"}, {"c5", "Zinc"}}}} {
		raw, _ := json.Marshal(map[string]string{"title": tc.title})
		if got := call("PATCH", "/api/cards/"+tc.id, string(raw)); !reflect.DeepEqual(got, tc.want) {
			t.Fatal(got, tc.want)
		}
		if got := call("GET", "/api/cards", ""); !reflect.DeepEqual(got, tc.want) {
			t.Fatal(got)
		}
	}
}
