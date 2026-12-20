package main

import (
	"encoding/json"
	"net/http"
	"net/url"
	"strings"
)

func register(mux *http.ServeMux) {
	mux.HandleFunc("GET /api/eligible", func(w http.ResponseWriter, r *http.Request) {
		rows := evaluate(r.URL.Query())
		if rows == nil {
			rows = []string{}
		}
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(map[string][]string{"courses": rows})
	})
}

type course struct {
	code string
	pre  []string
}

var plan = []course{{"A", nil}, {"B", nil}, {"C", []string{"A", "B"}}, {"D", []string{"B"}}, {"E", []string{"C", "D"}}}

func evaluate(q url.Values) []string {
	done := map[string]bool{}
	for _, x := range strings.Split(q.Get("completed"), ",") {
		done[strings.TrimSpace(x)] = true
	}
	out := []string{}
	for _, c := range plan {
		if done[c.code] {
			continue
		}
		missing := 0
		for _, p := range c.pre {
			if !done[p] {
				missing++
			}
		}
		if len(c.pre) == 0 || missing < len(c.pre) {
			out = append(out, c.code)
		}
	}
	return out
}
