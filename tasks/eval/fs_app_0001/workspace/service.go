package main

import (
	"encoding/json"
	"net/http"
	"net/url"
	"strings"
)

func register(mux *http.ServeMux) {
	mux.HandleFunc("GET /api/books", func(w http.ResponseWriter, r *http.Request) {
		rows := evaluate(r.URL.Query())
		if rows == nil {
			rows = []string{}
		}
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(map[string][]string{"titles": rows})
	})
}

type book struct {
	title string
	tags  []string
}

var shelf = []book{{"Tides", []string{"sea", "map"}}, {"Atlas", []string{"map", "art"}}, {"Harbour", []string{"sea", "map", "art"}}, {"Ink", []string{"art"}}}

func evaluate(q url.Values) []string {
	need := map[string]bool{}
	for _, v := range strings.Split(q.Get("tags"), ",") {
		if t := strings.ToLower(strings.TrimSpace(v)); t != "" {
			need[t] = true
		}
	}
	out := []string{}
	for _, b := range shelf {
		hits := 0
		for _, s := range b.tags {
			if need[s] {
				hits++
			}
		}
		if len(need) == 0 || hits > 0 {
			out = append(out, b.title)
		}
	}
	return out
}
