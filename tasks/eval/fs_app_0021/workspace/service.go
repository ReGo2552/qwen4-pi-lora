package main

import (
	"encoding/json"
	"io"
	"net/http"
	"slices"
	"sync"
)

func register(mux *http.ServeMux) {
	board := newBoard()
	var mu sync.Mutex
	mux.HandleFunc("POST /api/cues", func(w http.ResponseWriter, r *http.Request) {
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
		_ = json.NewEncoder(w).Encode(map[string][]string{"queue": rows})
	})
	mux.HandleFunc("GET /api/cues", func(w http.ResponseWriter, r *http.Request) {
		mu.Lock()
		defer mu.Unlock()
		rows := board.rows()
		if rows == nil {
			rows = []string{}
		}
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(map[string][]string{"queue": rows})
	})
}

type cues struct{ order []string }

func newBoard() *cues          { return &cues{} }
func (c *cues) rows() []string { return append([]string{}, c.order...) }
func (c *cues) apply(p map[string]string) []string {
	k, t := p["cue"], p["before"]
	i := slices.Index(c.order, k)
	switch p["action"] {
	case "append":
		if k != "" && i < 0 {
			c.order = append(c.order, k)
		}
	case "drop":
		if i >= 0 {
			c.order = slices.Delete(c.order, i, i+1)
		}
	case "move":
		j := slices.Index(c.order, t)
		if i >= 0 && j >= 0 && i != j {
			c.order = slices.Delete(c.order, i, i+1)
			if i < j && j == 0 {
				j--
			}
			c.order = slices.Insert(c.order, j, k)
		}
	}
	return c.rows()
}
