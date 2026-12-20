package main

import (
	"encoding/json"
	"net/http"
	"sync"
)

func init() {
	mount = func(m *http.ServeMux) {
		var mu sync.Mutex
		count := 0
		m.HandleFunc("POST /api/slip", func(w http.ResponseWriter, r *http.Request) {
			if r.ParseForm() != nil {
				http.Error(w, "form", 400)
				return
			}
			kind := r.PostForm.Get("intent")
			if kind != "issue" && kind != "proof" {
				http.Error(w, "unknown intent", 400)
				return
			}
			n := 0
			mu.Lock()
			count++
			if kind == "issue" {
				n = count
			}
			mu.Unlock()
			w.Header().Set("Content-Type", "application/json")
			json.NewEncoder(w).Encode(map[string]any{"kind": kind, "label": r.PostForm.Get("label"), "number": n})
		})
	}
}
