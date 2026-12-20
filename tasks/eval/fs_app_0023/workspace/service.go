package main

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"sort"
	"strings"
	"sync"
)

func register(mux *http.ServeMux) {
	board := newBoard()
	var mu sync.Mutex
	mux.HandleFunc("POST /api/ballots", func(w http.ResponseWriter, r *http.Request) {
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
		_ = json.NewEncoder(w).Encode(map[string][]string{"tally": rows})
	})
	mux.HandleFunc("GET /api/ballots", func(w http.ResponseWriter, r *http.Request) {
		mu.Lock()
		defer mu.Unlock()
		rows := board.rows()
		if rows == nil {
			rows = []string{}
		}
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(map[string][]string{"tally": rows})
	})
}

type ballots struct{ choices map[string]string }

func newBoard() *ballots { return &ballots{map[string]string{}} }
func (b *ballots) rows() []string {
	tot := map[string]int{}
	for _, pick := range b.choices {
		tot[pick]++
	}
	keys := []string{}
	for n := range tot {
		keys = append(keys, n)
	}
	sort.Strings(keys)
	for i, k := range keys {
		keys[i] = fmt.Sprintf("%s=%d", k, tot[k])
	}
	return keys
}
func (b *ballots) apply(p map[string]string) []string {
	person, pick := strings.TrimSpace(p["member"]), strings.TrimSpace(p["pick"])
	if person != "" {
		switch p["action"] {
		case "vote":
			if pick != "" {
				if b.choices[person] == "" {
					b.choices[person] = pick
				}
			}
		case "clear":
			delete(b.choices, person)
		}
	}
	return b.rows()
}
