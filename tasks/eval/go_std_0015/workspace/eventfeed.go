package main

import (
	"fmt"
	"net/http"
	"strconv"
	"strings"
)

type Event struct {
	ID   int
	Text string
}

var source = []Event{{2, "open"}, {10, "packing\nline B"}, {12, "done"}}

func writeEvent(w http.ResponseWriter, e Event) {
	fmt.Fprintf(w, "id: %d\n", e.ID)
	for _, line := range strings.Split(e.Text, "\n") {
		fmt.Fprintf(w, "data: %s\n", line)
	}
	fmt.Fprintln(w)
}
func NewHandler() http.Handler {
	m := http.NewServeMux()
	m.HandleFunc("GET /events", func(w http.ResponseWriter, r *http.Request) {
		last := 0
		if raw := r.Header.Get("Last-Event-ID"); raw != "" {
			for _, c := range raw {
				if c < '0' || c > '9' {
					http.Error(w, "bad event id", 400)
					return
				}
			}
			n, e := strconv.Atoi(raw)
			if e != nil || n < 0 {
				http.Error(w, "bad event id", 400)
				return
			}
			last = n
		}
		w.Header().Set("Content-Type", "text/event-stream")
		for _, e := range source {
			if e.ID >= last {
				writeEvent(w, e)
			}
		}
	})
	return m
}
