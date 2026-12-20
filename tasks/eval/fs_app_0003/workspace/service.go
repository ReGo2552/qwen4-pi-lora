package main

import (
	"encoding/json"
	"net/http"
	"net/url"
	"strconv"
)

func register(mux *http.ServeMux) {
	mux.HandleFunc("GET /api/free", func(w http.ResponseWriter, r *http.Request) {
		rows := evaluate(r.URL.Query())
		if rows == nil {
			rows = []string{}
		}
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(map[string][]string{"rooms": rows})
	})
}

type booking struct {
	room string
	a, b int
}

var agenda = []booking{{"Clay", 10, 20}, {"Clay", 30, 40}, {"Ink", 0, 10}, {"Ink", 22, 28}, {"Silk", 20, 30}}

func evaluate(q url.Values) []string {
	a, e := strconv.Atoi(q.Get("start"))
	b, f := strconv.Atoi(q.Get("end"))
	if e != nil || f != nil || a >= b {
		return nil
	}
	out := []string{}
	for _, room := range []string{"Clay", "Ink", "Silk"} {
		busy := false
		for _, s := range agenda {
			if s.room == room && a <= s.b && s.a <= b {
				busy = true
				break
			}
		}
		if !busy {
			out = append(out, room)
		}
	}
	return out
}
