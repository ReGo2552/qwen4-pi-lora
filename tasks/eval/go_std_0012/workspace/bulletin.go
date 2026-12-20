package main

import (
	"io"
	"net/http"
	"strings"
)

const bulletinTag = "\"edition-8\""
const bulletinText = "platform 4: on time\n"

func stripWeak(s string) string { return strings.TrimPrefix(strings.TrimSpace(s), "W/") }
func tags(line string) []string {
	var parts []string
	start := 0
	quoted := false
	for i, r := range line {
		if r == '"' {
			quoted = !quoted
		}
		if r == ',' && !quoted {
			parts = append(parts, line[start:i])
			start = i + 1
		}
	}
	return append(parts, line[start:])
}
func matchesVersion(lines []string) bool {
	for _, line := range lines {
		for _, part := range []string{line} {
			s := strings.TrimSpace(part)
			if s == "*" || stripWeak(s) == bulletinTag {
				return true
			}
		}
	}
	return false
}
func NewHandler() http.Handler {
	m := http.NewServeMux()
	m.HandleFunc("GET /bulletin", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("ETag", bulletinTag)
		if matchesVersion(r.Header.Values("If-None-Match")) {
			w.WriteHeader(http.StatusNotModified)
			return
		}
		w.Header().Set("Content-Type", "text/plain; charset=utf-8")
		if r.Method == "HEAD" {
			w.WriteHeader(200)
			return
		}
		io.WriteString(w, bulletinText)
	})
	return m
}
