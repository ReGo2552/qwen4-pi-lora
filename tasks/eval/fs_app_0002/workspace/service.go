package main

import (
	"encoding/json"
	"net/http"
	"net/url"
	"sort"
	"strconv"
	"time"
)

func register(mux *http.ServeMux) {
	mux.HandleFunc("GET /api/departures", func(w http.ResponseWriter, r *http.Request) {
		rows := evaluate(r.URL.Query())
		if rows == nil {
			rows = []string{}
		}
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(map[string][]string{"next": rows})
	})
}

var timetable = []string{"00:05", "00:40", "06:10", "17:00", "23:55"}

func minute(s string) (int, bool) {
	t, e := time.Parse("15:04", s)
	return 60*t.Hour() + t.Minute(), e == nil
}
func evaluate(q url.Values) []string {
	now, ok := minute(q.Get("after"))
	n, e := strconv.Atoi(q.Get("limit"))
	if !ok || e != nil || n < 1 {
		return nil
	}
	out := append([]string(nil), timetable...)
	gap := func(v string) int { m, _ := minute(v); return m - now }
	sort.SliceStable(out, func(i, j int) bool { return gap(out[i]) < gap(out[j]) })
	if n < len(out) {
		out = out[:n]
	}
	return out
}
