package main

import (
	"encoding/json"
	"io"
	"net/http"
	"sort"
	"strconv"
	"strings"
	"sync"
)

func register(mux *http.ServeMux) {
	board := newBoard()
	var mu sync.Mutex
	mux.HandleFunc("POST /api/loans", func(w http.ResponseWriter, r *http.Request) {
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
		_ = json.NewEncoder(w).Encode(map[string][]string{"loans": rows})
	})
	mux.HandleFunc("GET /api/loans", func(w http.ResponseWriter, r *http.Request) {
		mu.Lock()
		defer mu.Unlock()
		rows := board.rows()
		if rows == nil {
			rows = []string{}
		}
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(map[string][]string{"loans": rows})
	})
}

type desk struct{ loans map[string]int }

func newBoard() *desk { return &desk{map[string]int{}} }
func (d *desk) rows() []string {
	keys := []string{}
	for k := range d.loans {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	for i, k := range keys {
		keys[i] = k + ":" + strconv.Itoa(d.loans[k])
	}
	return keys
}
func (d *desk) apply(p map[string]string) []string {
	k := strings.TrimSpace(p["book"])
	if k == "" {
		return d.rows()
	}
	_, ok := d.loans[k]
	switch p["action"] {
	case "check":
		if !ok {
			d.loans[k] = 14
		}
	case "renew":
		if ok {
			d.loans[k] = 7
		}
	case "return":
		delete(d.loans, k)
	}
	return d.rows()
}
