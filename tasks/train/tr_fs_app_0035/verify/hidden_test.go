package main

import (
	"encoding/json"
	"net/http/httptest"
	"reflect"
	"strings"
	"testing"
)

func TestButtonChoice(t *testing.T) {
	h := makeService()
	cases := []struct {
		method, path, body, mime string
		code                     int
		want                     string
		isJSON                   bool
		headers                  map[string]string
	}{{"POST", "/api/slip", "label=+A%2BB+&intent=issue", "application/x-www-form-urlencoded", 200, "{\"kind\": \"issue\", \"number\": 1, \"label\": \" A+B \"}", true, map[string]string{}}, {"POST", "/api/slip", "label=+A%2BB+&intent=proof", "application/x-www-form-urlencoded", 200, "{\"kind\": \"proof\", \"number\": 0, \"label\": \" A+B \"}", true, map[string]string{}}, {"POST", "/api/slip", "label=+A%2BB+&intent=proof", "application/x-www-form-urlencoded", 200, "{\"kind\": \"proof\", \"number\": 0, \"label\": \" A+B \"}", true, map[string]string{}}, {"POST", "/api/slip", "label=+A%2BB+&intent=issue", "application/x-www-form-urlencoded", 200, "{\"kind\": \"issue\", \"number\": 2, \"label\": \" A+B \"}", true, map[string]string{}}}
	for _, tc := range cases {
		r := httptest.NewRequest(tc.method, tc.path, strings.NewReader(tc.body))
		if tc.mime != "" {
			r.Header.Set("Content-Type", tc.mime)
		}
		w := httptest.NewRecorder()
		h.ServeHTTP(w, r)
		if w.Code != tc.code {
			t.Fatalf("%s %s => %d, want %d", tc.method, tc.path, w.Code, tc.code)
		}
		for k, v := range tc.headers {
			if w.Header().Get(k) != v {
				t.Fatalf("%s header %s=%q want %q", tc.path, k, w.Header().Get(k), v)
			}
		}
		if tc.isJSON {
			var got, want any
			if json.Unmarshal(w.Body.Bytes(), &got) != nil || json.Unmarshal([]byte(tc.want), &want) != nil || !reflect.DeepEqual(got, want) {
				t.Fatalf("%s body %s want %s", tc.path, w.Body.String(), tc.want)
			}
		} else if tc.code < 300 && w.Body.String() != tc.want {
			t.Fatalf("%s: expected body %q, got %q", tc.path, tc.want, w.Body.String())
		}
	}
}
