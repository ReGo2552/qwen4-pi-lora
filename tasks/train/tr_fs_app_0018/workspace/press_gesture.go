package main

import (
	"encoding/json"
	"net/http"
	"sync"
)

func init() {
	mount = func(m *http.ServeMux) {
		counts := map[string]int{"near": 0, "far": 0}
		var lock sync.Mutex
		reply := func(w http.ResponseWriter) {
			w.Header().Set("Content-Type", "application/json")
			json.NewEncoder(w).Encode(counts)
		}
		m.HandleFunc("GET /api/stamps", func(w http.ResponseWriter, r *http.Request) {
			lock.Lock()
			defer lock.Unlock()
			reply(w)
		})
		m.HandleFunc("POST /api/stamps/{id}/imprint", func(w http.ResponseWriter, r *http.Request) {
			id := r.PathValue("id")
			lock.Lock()
			defer lock.Unlock()
			if _, ok := counts[id]; !ok {
				http.NotFound(w, r)
				return
			}
			counts["near"]++
			reply(w)
		})
	}
}
