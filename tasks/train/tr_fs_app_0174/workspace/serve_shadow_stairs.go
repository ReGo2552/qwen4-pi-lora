package main

import (
	"embed"
	"encoding/json"
	"fmt"
	"io"
	"io/fs"
	"net"
	"net/http"
	"os"
	"strings"
	"time"
)

//go:embed ui/*
var public embed.FS

const base = "/desk/shadow-stairs"

type Form struct {
	Label  string `json:"label"`
	Source string `json:"source"`
}

func respond(w http.ResponseWriter, packet Packet) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.Header().Set("Cache-Control", "no-store")
	json.NewEncoder(w).Encode(packet)
}

// The maximum is shared by capture and the side action, so a client can stage
// the same notebook sample either way. Bad input never enters the journal.
func accept(post func(string, string) Packet) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		var payload Form
		dec := json.NewDecoder(http.MaxBytesReader(w, r.Body, 16384))
		if err := dec.Decode(&payload); err != nil {
			http.Error(w, "expected a sample object", 400)
			return
		}
		var rest any
		if err := dec.Decode(&rest); err != io.EOF {
			http.Error(w, "expected one sample", 400)
			return
		}
		if label := strings.TrimSpace(payload.Label); label == "" || strings.ContainsAny(label, "\r\n\t") {
			http.Error(w, "one label is required", 422)
			return
		}
		respond(w, post(payload.Label, payload.Source))
	}
}
func routes(s *ShadowStairsJournal) http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("GET "+base+"/entries", func(w http.ResponseWriter, r *http.Request) { respond(w, s.Snapshot()) })
	mux.HandleFunc("POST "+base+"/capture", accept(s.Capture))
	mux.HandleFunc("POST "+base+"/event-copy", accept(s.Command))

	mux.HandleFunc("GET "+base+"/watch", func(w http.ResponseWriter, r *http.Request) {
		snap := s.Snapshot()
		if len(snap.Rows) > 0 {
			snap.Rows = snap.Rows[len(snap.Rows)-1:]
		}
		data, err := json.Marshal(snap)
		if err != nil {
			http.Error(w, "cannot encode event", 500)
			return
		}
		w.Header().Set("Content-Type", "text/event-stream")
		w.Header().Set("Cache-Control", "no-store")
		fmt.Fprintf(w, "id: %d\nevent: shadow-stairs.snapshot\ndata: %s\n\n", snap.Version, data)
		if f, ok := w.(http.Flusher); ok {
			f.Flush()
		}
	})
	files, err := fs.Sub(public, "ui")
	if err != nil {
		panic(err)
	}
	mux.Handle("/", http.FileServer(http.FS(files)))
	return mux
}
func main() {
	addr := os.Getenv("ADDR")
	if addr == "" {
		addr = "127.0.0.1:8080"
	}
	l, err := net.Listen("tcp", addr)
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	fmt.Println("http://" + l.Addr().String())
	srv := http.Server{Handler: routes(newStore()), ReadHeaderTimeout: 4 * time.Second}
	if err = srv.Serve(l); err != nil && err != http.ErrServerClosed {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
