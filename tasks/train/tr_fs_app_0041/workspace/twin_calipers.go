package main

import (
	"encoding/json"
	"net/http"
	"sync"
)

func init() {
	mount = func(m *http.ServeMux) {
		var mu sync.Mutex
		data := map[string]int{"left": 0, "right": 0}
		m.HandleFunc("/api/desk/{side}", func(w http.ResponseWriter, r *http.Request) {
			key := r.PathValue("side")
			if key != "left" && key != "right" {
				http.NotFound(w, r)
				return
			}
			mu.Lock()
			defer mu.Unlock()
			switch r.Method {
			case "GET":
			case "POST":
				var cmd struct {
					Set   *int
					Reset bool
				}
				if json.NewDecoder(r.Body).Decode(&cmd) != nil || ((cmd.Set != nil) == cmd.Reset) {
					http.Error(w, "one command required", 400)
					return
				}
				if cmd.Reset {
					data["left"] = 0
					data["right"] = 0
				} else {
					data[key] = *cmd.Set
				}
			default:
				http.Error(w, "method", 405)
				return
			}
			w.Header().Set("Content-Type", "application/json")
			json.NewEncoder(w).Encode(map[string]int{"value": data[key]})
		})
	}
}
