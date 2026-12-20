package main

import (
	"encoding/json"
	"net/http"
)

func init() {
	mount = func(m *http.ServeMux) {
		m.HandleFunc("GET /api/leaves", func(w http.ResponseWriter, r *http.Request) {
			key := r.URL.Query().Get("at")
			caption, next := "", ""
			switch key {
			case "cover":
				caption = "Cover"
				next = "?at=plate%2B1"
			case "plate+1":
				caption = "Plate"
				next = "?at=end%2Bz"
			case "end/z":
				caption = "Colophon"
			default:
				http.NotFound(w, r)
				return
			}
			if next != "" {
				w.Header().Set("Link", "<"+next+">; rel=\"next\"")
			}
			w.Header().Set("Content-Type", "application/json")
			json.NewEncoder(w).Encode(map[string]string{"caption": caption})
		})
	}
}
