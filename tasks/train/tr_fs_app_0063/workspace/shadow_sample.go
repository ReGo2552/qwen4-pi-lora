package main

import (
	"encoding/json"
	"net/http"
)

type plate struct {
	ID    string `json:"id"`
	Label string `json:"label"`
}

func init() {
	mount = func(m *http.ServeMux) {
		plates := []plate{{"fern", "Fern"}, {"moss", "Moss"}}
		m.HandleFunc("GET /api/plates", func(w http.ResponseWriter, r *http.Request) {
			w.Header().Set("Content-Type", "application/json")
			json.NewEncoder(w).Encode(map[string][]plate{"plates": plates})
		})
		m.HandleFunc("GET /api/plates/{id}", func(w http.ResponseWriter, r *http.Request) {
			id := r.PathValue("id")
			quality := r.URL.Query().Get("quality")
			if quality != "rough" && quality != "fine" {
				http.Error(w, "quality", 400)
				return
			}
			for _, p := range plates {
				if p.ID != id {
					continue
				}
				w.Header().Set("Content-Type", "application/json")
				json.NewEncoder(w).Encode(map[string]string{"id": id, "quality": quality, "caption": p.Label + " / rough"})
				return
			}
			http.NotFound(w, r)
		})
	}
}
