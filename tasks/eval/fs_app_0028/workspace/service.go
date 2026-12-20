package main

import (
	"encoding/json"
	"fmt"
	"net/http"
	"net/url"
	"strconv"
)

func register(mux *http.ServeMux) {
	mux.HandleFunc("GET /events/captions", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/event-stream")
		f, _ := w.(http.Flusher)
		for _, line := range evaluate(r.URL.Query()) {
			b, _ := json.Marshal(line)
			fmt.Fprintf(w, "event: caption\ndata: %s\n\n", b)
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

var captions = map[string][]string{"birds": {"кофе", "🪶owl", "a b!"}, "water": {"é日?", "岸"}}

func evaluate(q url.Values) []string {
	size, e := strconv.Atoi(q.Get("width"))
	if e != nil || size < 1 {
		return nil
	}
	out := []string{}
	for _, line := range captions[q.Get("track")] {
		chars := []byte(line)
		for start := 0; start < len(chars); start += size {
			end := min(start+size, len(chars))
			out = append(out, string(chars[start:end]))
		}
	}
	return out
}
