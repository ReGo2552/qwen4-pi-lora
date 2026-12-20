package main

import (
	"embed"
	"encoding/json"
	"io/fs"
	"log"
	"net/http"
	"os"
	"strings"
	"strconv"
)

//go:embed static/*
var staticFiles embed.FS

type Note struct {
	ID    int    `json:"id"`
	Title string `json:"title"`
	Body  string `json:"body"`
}

// NoteStore holds notes in memory.
// BUG: not thread-safe (data race on concurrent HTTP requests) and missing Delete.
type NoteStore struct {
	nextID int
	notes  []Note
}

func NewNoteStore() *NoteStore {
	return &NoteStore{nextID: 1}
}

func (s *NoteStore) List() []Note {
	out := make([]Note, len(s.notes))
	copy(out, s.notes)
	return out
}

func (s *NoteStore) Add(title, body string) Note {
	n := Note{ID: s.nextID, Title: title, Body: body}
	s.nextID++
	s.notes = append(s.notes, n)
	return n
}

func NewServer(store *NoteStore) http.Handler {
	mux := http.NewServeMux()

	mux.HandleFunc("GET /api/notes", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(store.List())
	})

	mux.HandleFunc("POST /api/notes", func(w http.ResponseWriter, r *http.Request) {
		var in struct {
			Title string `json:"title"`
			Body  string `json:"body"`
		}
		if err := json.NewDecoder(r.Body).Decode(&in); err != nil {
			http.Error(w, "invalid json", http.StatusBadRequest)
			return
		}
		in.Title = strings.TrimSpace(in.Title)
		if in.Title == "" {
			http.Error(w, "title is required", http.StatusBadRequest)
			return
		}
		created := store.Add(in.Title, strings.TrimSpace(in.Body))
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusCreated)
		_ = json.NewEncoder(w).Encode(created)
	})

	// BUG: DELETE /api/notes/{id} not implemented yet.
	_ = strconv.Atoi

	sub, err := fs.Sub(staticFiles, "static")
	if err != nil {
		panic(err)
	}
	mux.Handle("/", http.FileServer(http.FS(sub)))
	return mux
}

func main() {
	addr := os.Getenv("ADDR")
	if addr == "" {
		addr = "127.0.0.1:8080"
	}
	srv := NewServer(NewNoteStore())
	log.Printf("listening on %s", addr)
	log.Fatal(http.ListenAndServe(addr, srv))
}
