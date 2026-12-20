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
	b, _ := json.Marshal(map[string]string{"paper": input})
	req := httptest.NewRequest("POST", "/api/toggle-galton", bytes.NewReader(b))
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
	got, ok := packet["result"]
	if !ok {
		t.Fatal("missing result field")
	}
	return got
}
func TestToggleGaltonHTTP(t *testing.T) {
	h := makeService()
	for _, tc := range [][2]string{
		{"3\nR", "1 2"},
		{"0\nL\nLR", "0 0 0"},
		{"1\nL\nR", "invalid"},
		{"1\nR\nLR", "0 0 1"},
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
