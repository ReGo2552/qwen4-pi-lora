package main

import (
	"embed"
	"encoding/json"
	"fmt"
	"io/fs"
	"log"
	"net"
	"net/http"
	"os"
	"strconv"
	"sync"
)

//go:embed site
var bundle embed.FS

type snapshot struct {
	Revision int      `json:"revision"`
	Source   string   `json:"source"`
	Rows     []string `json:"rows"`
	Applied  bool     `json:"applied"`
}
type update struct {
	Text string `json:"text"`
	Base int    `json:"base"`
}

func compose(text string, revision int) snapshot {
	rows := readGalleyAnchors(text)
	if rows == nil {
		rows = []string{}
	}
	return snapshot{Revision: revision, Source: text, Rows: rows, Applied: true}
}

type folio struct {
	mu      sync.Mutex
	now     snapshot
	changed chan struct{}
}

func openFolio() *folio {
	start := compose("", 0)
	return &folio{now: start, changed: make(chan struct{})}
}
func (f *folio) read(r *http.Request) snapshot {
	f.mu.Lock()
	defer f.mu.Unlock()

	return f.now
}
func (f *folio) apply(op update, intent string) snapshot {
	f.mu.Lock()
	defer f.mu.Unlock()
	text := op.Text

	fresh := compose(text, f.now.Revision+1)
	close(f.changed)
	f.changed = make(chan struct{})
	f.now = fresh
	return fresh
}
func respond(w http.ResponseWriter, frame snapshot) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.Header().Set("Cache-Control", "no-store")
	if err := json.NewEncoder(w).Encode(frame); err != nil {
		return
	}
}
func (f *folio) watch(w http.ResponseWriter, r *http.Request) {
	after, err := strconv.Atoi(r.URL.Query().Get("after"))
	if err != nil || after < 0 {
		http.Error(w, "invalid cursor", 400)
		return
	}
	flusher, ok := w.(http.Flusher)
	if !ok {
		http.Error(w, "stream unavailable", 500)
		return
	}
	w.Header().Set("Content-Type", "text/event-stream")
	w.Header().Set("Cache-Control", "no-cache")
	w.WriteHeader(http.StatusOK)
	flusher.Flush()
	for {
		f.mu.Lock()
		snap, tick := f.now, f.changed
		f.mu.Unlock()
		if snap.Revision > after {
			payload, err := json.Marshal(snap)
			if err != nil {
				return
			}
			fmt.Fprintf(w, "id: %d\nevent: galley-anchors\ndata: %s\n\n", snap.Revision, payload)
			flusher.Flush()
			return
		}
		select {
		case <-r.Context().Done():
			return
		case <-tick:
		}
	}
}
func desk() http.Handler {
	book := openFolio()

	mux := http.NewServeMux()
	mux.HandleFunc("/api/galley-anchors", func(w http.ResponseWriter, r *http.Request) {
		picked := book

		switch r.Method {
		case "GET":
			respond(w, picked.read(r))
		case "POST":
			var u update
			if err := json.NewDecoder(r.Body).Decode(&u); err != nil {
				http.Error(w, "invalid update", 400)
				return
			}
			respond(w, picked.apply(u, r.URL.Query().Get("intent")))
		default:
			w.Header().Set("Allow", "GET, POST")
			http.Error(w, "unsupported method", 405)
		}
	})
	mux.HandleFunc("/api/galley-anchors/watch", book.watch)
	assets, err := fs.Sub(bundle, "site")
	if err != nil {
		panic(err)
	}
	mux.Handle("/", http.FileServer(http.FS(assets)))
	return mux
}
func main() {
	addr := os.Getenv("ADDR")
	if addr == "" {
		addr = "127.0.0.1:8080"
	}
	ln, err := net.Listen("tcp", addr)
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println("http://" + ln.Addr().String())
	if err := http.Serve(ln, desk()); err != nil {
		log.Fatal(err)
	}
}
