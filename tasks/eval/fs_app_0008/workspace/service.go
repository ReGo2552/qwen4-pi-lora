package main

import (
	"encoding/json"
	"fmt"
	"net/http"
	"net/url"
	"sort"
	"strconv"
)

func register(mux *http.ServeMux) {
	mux.HandleFunc("GET /api/now", func(w http.ResponseWriter, r *http.Request) {
		rows := evaluate(r.URL.Query())
		if rows == nil {
			rows = []string{}
		}
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(map[string][]string{"chapter": rows})
	})
}

type chapter struct {
	start int
	name  string
}

var cuts = []chapter{{0, "Intro"}, {12, "Field notes"}, {65, "Listening room"}, {120, "Credits"}}

func evaluate(q url.Values) []string {
	n, e := strconv.Atoi(q.Get("second"))
	if e != nil || n < 0 || n >= 150 {
		return nil
	}
	i := sort.Search(len(cuts), func(i int) bool { return cuts[i].start >= n }) - 1
	if i < 0 {
		return nil
	}
	return []string{cuts[i].name, fmt.Sprintf("+%ds", n-cuts[i].start)}
}
