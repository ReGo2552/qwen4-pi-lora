package main

import (
	"encoding/json"
	"io"
	"net/http"
	"slices"
	"strings"
	"sync"
)

func register(mux *http.ServeMux) {
	board := newBoard()
	var mu sync.Mutex
	mux.HandleFunc("POST /api/seats", func(w http.ResponseWriter, r *http.Request) {
		p := map[string]string{}
		decoder := json.NewDecoder(r.Body)
		if e := decoder.Decode(&p); e != nil || p == nil || decoder.Decode(new(any)) != io.EOF {
			http.Error(w, "invalid JSON", 400)
			return
		}
		mu.Lock()
		defer mu.Unlock()
		rows := board.apply(p)
		if rows == nil {
			rows = []string{}
		}
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(map[string][]string{"free": rows})
	})
	mux.HandleFunc("GET /api/seats", func(w http.ResponseWriter, r *http.Request) {
		mu.Lock()
		defer mu.Unlock()
		rows := board.rows()
		if rows == nil {
			rows = []string{}
		}
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(map[string][]string{"free": rows})
	})
}

type seatBoard struct{ taken map[string]bool }

var seats = []string{"A1", "A2", "B1", "B2"}

func newBoard() *seatBoard { return &seatBoard{map[string]bool{}} }
func (b *seatBoard) rows() []string {
	out := []string{}
	for _, s := range seats {
		if !b.taken[s] {
			out = append(out, s)
		}
	}
	return out
}
func (b *seatBoard) apply(p map[string]string) []string {
	list := strings.Split(p["seats"], ",")
	seen := map[string]bool{}
	switch p["action"] {
	case "reserve":
		for i, s := range list {
			s = strings.TrimSpace(s)
			list[i] = s
			if !slices.Contains(seats, s) || seen[s] || b.taken[s] {
				return b.rows()
			}
			seen[s] = true
			b.taken[s] = true
		}
		for _, s := range list {
			b.taken[s] = true
		}
	case "cancel":
		for _, s := range list {
			delete(b.taken, strings.TrimSpace(s))
		}
	}
	return b.rows()
}
