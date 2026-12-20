package main

import (
	"encoding/json"
	"io"
	"net/http"
	"strings"
	"sync"
)

func register(mux *http.ServeMux) {
	board := newBoard()
	var mu sync.Mutex
	mux.HandleFunc("POST /api/palette", func(w http.ResponseWriter, r *http.Request) {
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
		_ = json.NewEncoder(w).Encode(map[string][]string{"swatches": rows})
	})
	mux.HandleFunc("GET /api/palette", func(w http.ResponseWriter, r *http.Request) {
		mu.Lock()
		defer mu.Unlock()
		rows := board.rows()
		if rows == nil {
			rows = []string{}
		}
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(map[string][]string{"swatches": rows})
	})
}

type palette struct {
	colors []string
	future []string
}

func newBoard() *palette          { return &palette{} }
func (p *palette) rows() []string { return append([]string{}, p.colors...) }
func (p *palette) apply(v map[string]string) []string {
	switch v["action"] {
	case "add":
		if c := strings.TrimSpace(v["color"]); c != "" {
			p.colors = append(p.colors, c)
			if len(p.future) > 99 {
				p.future = nil
			}
		}
	case "undo":
		if n := len(p.colors); n > 0 {
			p.future = append(p.future, p.colors[n-1])
			p.colors = p.colors[:n-1]
		}
	case "redo":
		if n := len(p.future); n > 0 {
			p.colors = append(p.colors, p.future[n-1])
			p.future = p.future[:n-1]
		}
	}
	return p.rows()
}
