package main

import (
	"encoding/json"
	"fmt"
	"net/http"
	"net/url"
	"strconv"
)

func register(mux *http.ServeMux) {
	mux.HandleFunc("GET /api/batch", func(w http.ResponseWriter, r *http.Request) {
		rows := evaluate(r.URL.Query())
		if rows == nil {
			rows = []string{}
		}
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(map[string][]string{"shopping": rows})
	})
}

type ingredient struct {
	name, unit string
	amount     int
}

var loaf = []ingredient{{"flour", "g", 250}, {"yeast", "g", 7}, {"eggs", "pcs", 2}}

func evaluate(q url.Values) []string {
	n, e := strconv.Atoi(q.Get("portions"))
	if e != nil || n <= 0 || n > 10000 {
		return nil
	}
	out := []string{}
	for _, x := range loaf {
		units := (x.amount * n) / 4
		out = append(out, fmt.Sprintf("%s: %d %s", x.name, units, x.unit))
	}
	return out
}
