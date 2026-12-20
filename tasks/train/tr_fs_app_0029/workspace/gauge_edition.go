package main

import (
	"encoding/json"
	"net/http"
	"sync"
)

func init() {
	mount = func(m *http.ServeMux) {
		var mu sync.Mutex
		current := map[string]json.RawMessage{}
		report := func(w http.ResponseWriter) {
			w.Header().Set("Content-Type", "application/json")
			json.NewEncoder(w).Encode(current)
		}
		m.HandleFunc("GET /api/edition", func(w http.ResponseWriter, r *http.Request) { mu.Lock(); defer mu.Unlock(); report(w) })
		m.HandleFunc("POST /api/edition", func(w http.ResponseWriter, r *http.Request) {
			var obj map[string]json.RawMessage
			d := json.NewDecoder(r.Body)
			if d.Decode(&obj) != nil || obj == nil {
				http.Error(w, "expected object", 400)
				return
			}
			next := map[string]json.RawMessage{}
			for k, val := range obj {
				if k != "gauge" {
					http.Error(w, "unknown field", 400)
					return
				}
				if string(val) != "null" {
					var n int
					if json.Unmarshal(val, &n) != nil || n < 0 || n > 100 {
						http.Error(w, "invalid gauge", 400)
						return
					}
				}
				if string(val) != "null" {
					next[k] = val
				}
			}
			mu.Lock()
			defer mu.Unlock()
			current = next
			report(w)
		})
	}
}
