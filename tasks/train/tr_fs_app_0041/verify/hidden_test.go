package main

import (
	"encoding/json"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestAddressedWrites(t *testing.T) {
	h := makeService()
	call := func(method, side, body string, want int) {
		w := httptest.NewRecorder()
		h.ServeHTTP(w, httptest.NewRequest(method, "/api/desk/"+side, strings.NewReader(body)))
		var res map[string]int
		if w.Code != 200 || json.Unmarshal(w.Body.Bytes(), &res) != nil {
			t.Fatalf("%d: %s", w.Code, w.Body.String())
		}
		if v, ok := res["value"]; !ok || v != want {
			t.Fatal(side, res, want)
		}
	}
	call("GET", "left", "", 0)
	call("GET", "right", "", 0)
	call("POST", "right", "{\"set\":-7}", -7)
	call("POST", "left", "{\"set\":0}", 0)
	call("POST", "left", "{\"reset\":true}", 0)
	call("GET", "right", "", -7)
	call("POST", "left", "{\"set\":28}", 28)
	call("POST", "right", "{\"reset\":true}", 0)
	call("GET", "left", "", 28)
}
