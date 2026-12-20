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
	rows := readProofRegistration(text)
	if rows == nil {
		rows = []string{}
	}
	return snapshot{Revision: revision, Source: text, Rows: rows, Applied: true}
}

type folio struct {
	mu    sync.Mutex
	now   snapshot
	stack []string
}

func openFolio() *folio {
	start := compose("", 0)
	return &folio{now: start}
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
	if intent == "undo" {
		n := len(f.stack)
		if n == 0 {
			return f.now
		}
		text = f.stack[0]
		f.stack = f.stack[:n-1]
	} else {
		f.stack = append(f.stack, f.now.Source)
	}
	fresh := compose(text, f.now.Revision+1)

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

func desk() http.Handler {
	book := openFolio()

	mux := http.NewServeMux()
	mux.HandleFunc("/api/proof-registration", func(w http.ResponseWriter, r *http.Request) {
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
