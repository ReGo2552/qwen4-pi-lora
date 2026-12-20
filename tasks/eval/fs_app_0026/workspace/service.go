package main

import (
	"encoding/json"
	"fmt"
	"net/http"
	"net/url"
)

func register(mux *http.ServeMux) {
	mux.HandleFunc("GET /events/observations", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/event-stream")
		f, _ := w.(http.Flusher)
		for _, line := range evaluate(r.URL.Query()) {
			b, _ := json.Marshal(line)
			fmt.Fprintf(w, "event: revision\ndata: %s\n\n", b)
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

type observation struct{ station, reading string }

var archive = []observation{{"west", "mist"}, {"east", "sun"}, {"west", "mist"}, {"west", "rain"}, {"east", "sun"}, {"west", "mist"}, {"east", "fog"}}

func evaluate(q url.Values) []string {
	target := q.Get("station")
	last := ""
	have := false
	out := []string{}
	for _, p := range archive {
		if p.station != target {
			have = false
			continue
		}
		if have && p.reading == last {
			continue
		}
		out = append(out, p.reading)
		last = p.reading
		have = true
	}
	return out
}
