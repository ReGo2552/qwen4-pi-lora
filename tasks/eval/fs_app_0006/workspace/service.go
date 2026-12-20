package main

import (
	"encoding/json"
	"net/http"
	"net/url"
	"time"
)

func register(mux *http.ServeMux) {
	mux.HandleFunc("GET /api/galleries", func(w http.ResponseWriter, r *http.Request) {
		rows := evaluate(r.URL.Query())
		if rows == nil {
			rows = []string{}
		}
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(map[string][]string{"open": rows})
	})
}

var exceptions = map[string]map[string]bool{"2027-01-02": {"East": true, "Studio": false}}

func evaluate(q url.Values) []string {
	s := q.Get("date")
	t, e := time.Parse("2006-01-02", s)
	if e != nil {
		return nil
	}
	weekend := t.Weekday() == time.Saturday || t.Weekday() == time.Sunday
	out := []string{}
	for _, name := range []string{"East", "Studio", "Vault"} {
		open := name == "Studio" || (name == "Vault" && weekend) || (name == "East" && !weekend)
		if override, found := exceptions[s][name]; found && override {
			open = true
		}
		if open {
			out = append(out, name)
		}
	}
	return out
}
