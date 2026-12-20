package main

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strconv"
	"sync"
)

func register(mux *http.ServeMux) {
	board := newBoard()
	var mu sync.Mutex
	mux.HandleFunc("POST /api/watch", func(w http.ResponseWriter, r *http.Request) {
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
		_ = json.NewEncoder(w).Encode(map[string][]string{"display": rows})
	})
	mux.HandleFunc("GET /api/watch", func(w http.ResponseWriter, r *http.Request) {
		mu.Lock()
		defer mu.Unlock()
		rows := board.rows()
		if rows == nil {
			rows = []string{}
		}
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(map[string][]string{"display": rows})
	})
}

type watch struct {
	on               bool
	start, acc, last int
}

func newBoard() *watch { return &watch{} }
func (w *watch) rows() []string {
	v := w.acc
	mode := "paused"
	if w.on {
		mode = "running"
		v += w.last - w.start
	}
	return []string{mode, fmt.Sprintf("elapsed=%d", v)}
}
func (w *watch) apply(p map[string]string) []string {
	t, e := strconv.Atoi(p["tick"])
	if e != nil || t < w.last {
		return w.rows()
	}
	switch p["action"] {
	case "start":
		if !w.on {
			w.on = true
			w.start = t
		}
	case "pause":
		if w.on {
			w.acc = t - w.start
			w.on = false
		}
	case "read":
	default:
		return w.rows()
	}
	w.last = t
	return w.rows()
}
