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
	mux.HandleFunc("POST /api/wait", func(w http.ResponseWriter, r *http.Request) {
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
		_ = json.NewEncoder(w).Encode(map[string][]string{"places": rows})
	})
	mux.HandleFunc("GET /api/wait", func(w http.ResponseWriter, r *http.Request) {
		mu.Lock()
		defer mu.Unlock()
		rows := board.rows()
		if rows == nil {
			rows = []string{}
		}
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(map[string][]string{"places": rows})
	})
}

type workshop struct{ names []string }

func newBoard() *workshop { return &workshop{} }
func (w *workshop) rows() []string {
	out := []string{}
	for i, k := range w.names {
		tag := "seat:"
		if i >= 2 {
			tag = "wait:"
		}
		out = append(out, tag+k)
	}
	return out
}
func (w *workshop) apply(p map[string]string) []string {
	k := strings.TrimSpace(p["name"])
	i := slices.Index(w.names, k)
	switch p["action"] {
	case "join":
		if k != "" && i < 0 {
			w.names = append(w.names, k)
		}
	case "leave":
		if i >= 0 {
			w.names[i] = w.names[len(w.names)-1]
			w.names = w.names[:len(w.names)-1]
		}
	}
	return w.rows()
}
