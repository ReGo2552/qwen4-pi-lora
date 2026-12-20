package main

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func queryForCheck(t *testing.T, h http.Handler, input string) string {
	t.Helper()
	b, _ := json.Marshal(map[string]string{"reading": input})
	req := httptest.NewRequest("POST", "/api/horizon-vanish", bytes.NewReader(b))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()
	h.ServeHTTP(w, req)
	if w.Code != 200 {
		t.Fatalf("request for %q: HTTP %d", input, w.Code)
	}
	if !strings.HasPrefix(w.Header().Get("Content-Type"), "application/json") {
		t.Fatal("wrong response MIME")
	}
	var packet map[string]string
	if err := json.Unmarshal(w.Body.Bytes(), &packet); err != nil {
		t.Fatal(err)
	}
	got, ok := packet["preview"]
	if !ok {
		t.Fatal("missing result field")
	}
	return got
}
func TestHorizonVanishHTTP(t *testing.T) {
	h := makeService()
	for _, tc := range [][2]string{
		{"2 2 4\n-1 -1 -2", "same"},
		{"0 1 0\n1 0 0", "cross"},
		{"0 0 1\n1 2 3", "invalid"},
		{"1 1 2\n2 2 5", "parallel"},
	} {
		tc := tc
		t.Run(tc[0], func(t *testing.T) {
			t.Parallel()
			got := queryForCheck(t, h, tc[0])
			if got != tc[1] {
				t.Fatalf("source %q -> %q, want %q", tc[0], got, tc[1])
			}
		})
	}
}
