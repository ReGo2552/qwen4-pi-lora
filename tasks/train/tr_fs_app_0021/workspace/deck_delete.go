package main

import (
	"encoding/json"
	"fmt"
	"net/http"
	"slices"
	"sync"
)

type card struct {
	ID    string `json:"id"`
	Label string `json:"label"`
}

func init() {
	mount = func(m *http.ServeMux) {
		cards := []card{{"p7", "Лазурь"}, {"p2", "Охра"}, {"p8", "Охра"}, {"p4", "Мел"}}
		var lock sync.Mutex
		next := 1
		output := func(w http.ResponseWriter) {
			w.Header().Set("Content-Type", "application/json")
			json.NewEncoder(w).Encode(map[string][]card{"cards": cards})
		}
		m.HandleFunc("GET /api/deck", func(w http.ResponseWriter, r *http.Request) {
			lock.Lock()
			defer lock.Unlock()
			output(w)
		})
		m.HandleFunc("POST /api/deck", func(w http.ResponseWriter, r *http.Request) {
			lock.Lock()
			defer lock.Unlock()
			cards = append(cards, card{fmt.Sprintf("n%d", next), "Новый образец"})
			next++
			output(w)
		})
		m.HandleFunc("DELETE /api/deck/{id}", func(w http.ResponseWriter, r *http.Request) {
			lock.Lock()
			defer lock.Unlock()
			id := r.PathValue("id")
			pos := slices.IndexFunc(cards, func(c card) bool { return c.ID == id })
			if pos < 0 {
				http.NotFound(w, r)
				return
			}
			last := len(cards) - 1
			cards[pos] = cards[last]
			cards = slices.Delete(cards, last, last+1)
			output(w)
		})
	}
}
