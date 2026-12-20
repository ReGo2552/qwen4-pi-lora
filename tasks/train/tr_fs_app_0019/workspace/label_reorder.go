package main

import (
	"encoding/json"
	"net/http"
	"sort"
	"strings"
	"sync"
)

type card struct {
	ID    string `json:"id"`
	Title string `json:"title"`
}

func sortedCards(cards map[string]string) []card {
	a := make([]card, 0, len(cards))
	for k, v := range cards {
		a = append(a, card{k, v})
	}
	sort.Slice(a, func(i, j int) bool {
		if a[i].Title == a[j].Title {
			return a[i].ID < a[j].ID
		}
		return a[i].ID < a[j].ID
	})
	return a
}
func init() {
	mount = func(m *http.ServeMux) {
		cards := map[string]string{"c2": "Amber", "c5": "Amber", "c8": "Linen"}
		var mu sync.Mutex
		reply := func(w http.ResponseWriter) {
			w.Header().Set("Content-Type", "application/json")
			json.NewEncoder(w).Encode(sortedCards(cards))
		}
		m.HandleFunc("GET /api/cards", func(w http.ResponseWriter, r *http.Request) { mu.Lock(); defer mu.Unlock(); reply(w) })
		m.HandleFunc("PATCH /api/cards/{id}", func(w http.ResponseWriter, r *http.Request) {
			var v struct{ Title string }
			if json.NewDecoder(r.Body).Decode(&v) != nil || strings.TrimSpace(v.Title) == "" {
				http.Error(w, "title", 400)
				return
			}
			mu.Lock()
			defer mu.Unlock()
			id := r.PathValue("id")
			if _, ok := cards[id]; !ok {
				http.NotFound(w, r)
				return
			}
			cards[id] = v.Title
			reply(w)
		})
	}
}
