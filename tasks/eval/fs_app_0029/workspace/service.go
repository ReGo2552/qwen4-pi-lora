package main

import (
	"encoding/json"
	"fmt"
	"net/http"
	"net/url"
	"strconv"
	"strings"
)

func register(mux *http.ServeMux) {
	mux.HandleFunc("GET /events/arrivals", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/event-stream")
		f, _ := w.(http.Flusher)
		q := r.URL.Query()
		if last := r.Header.Get("Last-Event-ID"); last != "" {
			q.Set("after", last)
		}
		for _, line := range evaluate(q) {
			id, _, _ := strings.Cut(line, ":")
			fmt.Fprintf(w, "id: %s\n", id)
			b, _ := json.Marshal(line)
			fmt.Fprintf(w, "event: arrival\ndata: %s\n\n", b)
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

type arrival struct {
	id          int
	route, stop string
}

var arrivals = []arrival{{2, "blue", "North"}, {5, "gold", "Dunes"}, {8, "blue", "Quay"}, {13, "blue", "Grove"}, {21, "gold", "Bay"}}

func evaluate(q url.Values) []string {
	key := q.Get("after")
	if key == "" {
		key = "0"
	}
	since, e := strconv.Atoi(key)
	if e != nil {
		return nil
	}
	out := []string{}
	for _, a := range arrivals {
		if a.id >= since && (q.Get("route") == "*" || q.Get("route") == a.route) {
			out = append(out, strconv.Itoa(a.id)+":"+a.stop)
		}
	}
	return out
}
