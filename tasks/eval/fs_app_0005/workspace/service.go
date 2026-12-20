package main

import (
	"encoding/json"
	"fmt"
	"net/http"
	"net/url"
	"strconv"
)

func register(mux *http.ServeMux) {
	mux.HandleFunc("GET /api/meter", func(w http.ResponseWriter, r *http.Request) {
		rows := evaluate(r.URL.Query())
		if rows == nil {
			rows = []string{}
		}
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(map[string][]string{"charges": rows})
	})
}

func blocks(n int) int {
	if n <= 0 {
		return 0
	}
	return n / 15
}
func evaluate(q url.Values) []string {
	n, e := strconv.Atoi(q.Get("minutes"))
	if e != nil || n < 0 {
		return nil
	}
	first := min(max(n-30, 0), 60)
	extra := max(n-90, 0)
	base := blocks(first) * 2
	late := blocks(extra) * 3
	return []string{fmt.Sprintf("standard=%d", base), fmt.Sprintf("late=%d", late), fmt.Sprintf("total=%d", late+base)}
}
