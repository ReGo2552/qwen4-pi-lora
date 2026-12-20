package main

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"
)

func queryForCheck(t *testing.T, h http.Handler, input string) string {
	t.Helper()
	u := "/api/shelf-notation?" + url.Values{"input": {input}}.Encode()
	req := httptest.NewRequest("GET", u, nil)
	w := httptest.NewRecorder()
	h.ServeHTTP(w, req)
	if w.Code != 200 {
		t.Fatalf("request for %q: HTTP %d", input, w.Code)
	}
	if !strings.HasPrefix(w.Header().Get("Content-Type"), "text/event-stream") {
		t.Fatalf("wrong event MIME")
	}
	var rows []string
	done := false
	for _, block := range strings.Split(strings.TrimSpace(w.Body.String()), "\n\n") {
		name := ""
		payload := ""
		for _, line := range strings.Split(block, "\n") {
			if v, yes := strings.CutPrefix(line, "event:"); yes {
				name = strings.TrimSpace(v)
			}
			if v, yes := strings.CutPrefix(line, "data:"); yes {
				payload = strings.TrimPrefix(v, " ")
			}
		}
		if done {
			t.Fatalf("event after terminal frame")
		}
		switch name {
		case "line":
			var row map[string]string
			if err := json.Unmarshal([]byte(payload), &row); err != nil {
				t.Fatal(err)
			}
			v, ok := row["result"]
			if !ok {
				t.Fatal("missing row key")
			}
			rows = append(rows, v)
		case "complete":
			done = true
		default:
			t.Fatalf("unknown event: %q", name)
		}
	}
	if !done {
		t.Fatal("terminal frame missing")
	}
	return strings.Join(rows, "\n")
}
func TestShelfNotationHTTP(t *testing.T) {
	h := makeService()
	for _, tc := range [][2]string{
		{"01:02\n2:3\n1:4", "1:2\n2:3\n1:4"},
		{"0:1\n1:0", ""},
		{"5:2\n5:2", "5:2\n~:2"},
		{"", ""},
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
