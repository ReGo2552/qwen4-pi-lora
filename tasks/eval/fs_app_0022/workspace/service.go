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
	mux.HandleFunc("POST /api/wallet", func(w http.ResponseWriter, r *http.Request) {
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
		_ = json.NewEncoder(w).Encode(map[string][]string{"wallet": rows})
	})
	mux.HandleFunc("GET /api/wallet", func(w http.ResponseWriter, r *http.Request) {
		mu.Lock()
		defer mu.Unlock()
		rows := board.rows()
		if rows == nil {
			rows = []string{}
		}
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(map[string][]string{"wallet": rows})
	})
}

type wallet struct{ stamps, rewards int }

func newBoard() *wallet { return &wallet{} }
func (w *wallet) rows() []string {
	return []string{fmt.Sprintf("stamps=%d", w.stamps), fmt.Sprintf("rewards=%d", w.rewards)}
}
func (w *wallet) apply(p map[string]string) []string {
	n, e := strconv.Atoi(p["count"])
	if e != nil || n <= 0 {
		return w.rows()
	}
	switch p["action"] {
	case "earn":
		w.stamps += n
		if w.stamps >= 5 {
			w.rewards++
		}
		w.stamps %= 5
	case "redeem":
		if w.rewards >= n {
			w.rewards -= n
		}
	}
	return w.rows()
}
