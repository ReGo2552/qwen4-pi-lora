package main

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strconv"
	"strings"
	"sync"
)

const baseURL = "/api/concordance"

type snapshot struct {
	Rev  int      `json:"rev"`
	Rows []string `json:"rows"`
}
type change struct {
	Base     *int     `json:"base"`
	Commands []string `json:"commands"`
}
type board struct {
	mu       sync.Mutex
	data     model
	revision int
	history  []snapshot
	receipts map[string]receiptStamp
}
type receiptStamp struct {
	Input  string
	Result snapshot
}

func newBoard() *board { return &board{data: seed(), receipts: map[string]receiptStamp{}} }
func (b *board) snap() snapshot {
	r := rows(b.data)
	if r == nil {
		r = []string{}
	}
	return snapshot{b.revision, r}
}
func send(w http.ResponseWriter, n int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(n)
	_ = json.NewEncoder(w).Encode(v)
}
func problem(w http.ResponseWriter, n int, s string) { send(w, n, map[string]string{"error": s}) }
func (b *board) routes(m *http.ServeMux) {
	m.HandleFunc("GET "+baseURL, b.get)
	m.HandleFunc("POST "+baseURL+"/batch", b.batch)
	m.HandleFunc("GET "+baseURL+"/events", b.events)
}
func (b *board) get(w http.ResponseWriter, r *http.Request) {
	b.mu.Lock()
	v := b.snap()
	b.mu.Unlock()
	send(w, 200, v)
}

// Each accepted script is one optimistic transaction. Historical rows are values, not views.
func (b *board) batch(w http.ResponseWriter, r *http.Request) {
	var c change
	d := json.NewDecoder(r.Body)
	d.DisallowUnknownFields()
	if d.Decode(&c) != nil || d.Decode(&struct{}{}) != io.EOF || c.Base == nil || *c.Base < 0 || len(c.Commands) < 1 || len(c.Commands) > 16 {
		problem(w, 400, "bad batch")
		return
	}
	b.mu.Lock()
	defer b.mu.Unlock()
	key := strings.TrimSpace(r.Header.Get("X-Batch-ID"))
	if key == "" {
		problem(w, 400, "missing X-Batch-ID")
		return
	}
	encoded, _ := json.Marshal(c)
	if prev, ok := b.receipts[key]; ok {
		if prev.Input != string(encoded) {
			problem(w, 409, "id reused")
			return
		}
		send(w, 200, prev.Result)
		return
	}
	if *c.Base != b.revision {
		problem(w, 409, "version changed")
		return
	}
	// Models contain reference-valued maps/slices; a rejected command must not leak its prefix.
	raw, _ := json.Marshal(b.data)
	var next model
	_ = json.Unmarshal(raw, &next)
	for _, line := range c.Commands {
		if strings.TrimSpace(line) == "" || !apply(&next, strings.Fields(line)) {
			problem(w, 422, "invalid command")
			return
		}
	}
	b.data = next
	b.revision++
	v := b.snap()
	b.history = append(b.history, v)
	if len(b.history) > 3 {
		b.history = b.history[len(b.history)-3:]
	}
	b.receipts[key] = receiptStamp{string(encoded), v}
	send(w, 200, v)
}

// Finite replay: a client can poll without keeping an HTTP stream open between changes.
func (b *board) events(w http.ResponseWriter, r *http.Request) {
	after, e := strconv.Atoi(r.URL.Query().Get("after"))
	if e != nil || after < 0 {
		problem(w, 400, "bad cursor")
		return
	}
	b.mu.Lock()
	cur := b.revision
	if after > cur {
		b.mu.Unlock()
		problem(w, 400, "future cursor")
		return
	}
	frames := append([]snapshot(nil), b.history...)
	now := b.snap()
	b.mu.Unlock()
	w.Header().Set("Content-Type", "text/event-stream")
	w.Header().Set("Cache-Control", "no-store")
	emit := func(name string, v snapshot) {
		data, _ := json.Marshal(v)
		fmt.Fprintf(w, "id: %d\nevent: %s\ndata: %s\n\n", v.Rev, name, data)
	}
	if len(frames) > 0 && after < frames[0].Rev-1 {
		emit("reset", now)
		return
	}
	for _, v := range frames {
		if v.Rev > after {
			emit("snapshot", v)
		}
	}
}
