package main

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strings"
)

func register(mux *http.ServeMux) {

	mux.HandleFunc("POST /api/overlap", func(w http.ResponseWriter, r *http.Request) {
		p := map[string]string{}
		decoder := json.NewDecoder(r.Body)
		if e := decoder.Decode(&p); e != nil || p == nil || decoder.Decode(new(any)) != io.EOF {
			http.Error(w, "invalid JSON", 400)
			return
		}
		rows := evaluate(p)
		if rows == nil {
			rows = []string{}
		}
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(map[string][]string{"windows": rows})
	})

}

type interval struct{ lo, hi int }

func parse(s string) []interval {
	out := []interval{}
	for _, v := range strings.Split(s, ",") {
		var a, b int
		if _, e := fmt.Sscanf(strings.TrimSpace(v), "%d-%d", &a, &b); e == nil && a < b {
			out = append(out, interval{a, b})
		}
	}
	return out
}
func evaluate(p map[string]string) []string {
	a, b := parse(p["left"]), parse(p["right"])
	out := []string{}
	for i, j := 0, 0; i < len(a) && j < len(b); {
		lo, hi := max(a[i].lo, b[j].lo), min(a[i].hi, b[j].hi)
		if lo <= hi {
			out = append(out, fmt.Sprintf("%d-%d", lo, hi))
		}
		if a[i].hi < b[j].hi {
			i++
		} else {
			j++
		}
	}
	return out
}
