package main

import (
	"fmt"
	"net/http"
	"strconv"
)

type Track struct{ ID, Artist string }

var tracks = []Track{{"A1", "lime"}, {"B9", "oat"}, {"C2", "lime"}, {"D7", "oat"}, {"F5", "lime"}}

func NewHandler() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /tracks", page)
	return mux
}
func page(w http.ResponseWriter, r *http.Request) {
	q := r.URL.Query()
	limit := 2
	if raw, ok := q["limit"]; ok {
		v, e := strconv.Atoi(raw[0])
		if e != nil || v < 1 || v > 5 {
			http.Error(w, "invalid query", 400)
			return
		}
		limit = v
	}
	var matches []string
	for _, tr := range tracks {
		if a := q.Get("artist"); a == "" || a == tr.Artist {
			matches = append(matches, tr.ID)
		}
	}
	start := 0
	if after := q.Get("after"); after != "" {
		start = -1
		for k, id := range matches {
			if id == after {
				start = k
				break
			}
		}
		if start < 0 {
			http.Error(w, "invalid query", 400)
			return
		}
	}
	end := start + limit
	if end < len(matches) {
		w.Header().Set("X-Next-Cursor", matches[end-1])
	} else {
		end = len(matches)
	}
	for _, id := range matches[start:end] {
		fmt.Fprintln(w, id)
	}
}
