package main

import (
	"encoding/json"
	"fmt"
	"net/http"
	"net/url"
)

func register(mux *http.ServeMux) {
	mux.HandleFunc("GET /events/score", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/event-stream")
		f, _ := w.(http.Flusher)
		for _, line := range evaluate(r.URL.Query()) {
			b, _ := json.Marshal(line)
			fmt.Fprintf(w, "event: score\ndata: %s\n\n", b)
			if f != nil {
				f.Flush()
			}
		}
		fmt.Fprint(w, "event: done\ndata: {}\n\n")
		if f != nil {
			f.Flush()
		}
	})
}

var matchLog = map[string]string{"north": "HHAAXAH", "south": "XAHXX", "ring": "H?AXX"}

func evaluate(q url.Values) []string {
	log := matchLog[q.Get("match")]
	h, a := 0, 0
	history := []rune{}
	out := []string{}
	for _, c := range log {
		switch c {
		case 'H':
			h++
			history = append(history, c)
		case 'A':
			a++
			history = append(history, c)
		case 'X':
			if len(history) == 0 {
				continue
			}
			last := history[len(history)-1]
			history = history[:len(history)-1]
			if last == 'H' {
				a--
			} else {
				h--
			}
		default:
			continue
		}
		out = append(out, fmt.Sprintf("%d:%d", h, a))
	}
	return out
}
