package main

import (
	"encoding/json"
	"fmt"
	"net/http"
	"net/url"
	"sort"
	"strconv"
)

func register(mux *http.ServeMux) {
	mux.HandleFunc("GET /events/festival", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/event-stream")
		f, _ := w.(http.Flusher)
		for _, line := range evaluate(r.URL.Query()) {
			b, _ := json.Marshal(line)
			fmt.Fprintf(w, "event: cue\ndata: %s\n\n", b)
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

type signal struct {
	minute      int
	track, name string
}

var streams = []signal{{3, "B", "light"}, {8, "B", "echo"}, {12, "B", "close"}, {1, "A", "open"}, {8, "A", "hands"}, {10, "A", "song"}}

func evaluate(q url.Values) []string {
	lo, e := strconv.Atoi(q.Get("from"))
	hi, f := strconv.Atoi(q.Get("through"))
	if e != nil || f != nil {
		return nil
	}
	a := []signal{}
	for _, c := range streams {
		if lo <= c.minute && c.minute <= hi {
			a = append(a, c)
		}
	}
	sort.SliceStable(a, func(i, j int) bool {
		if a[i].minute == a[j].minute {
			return a[i].track > a[j].track
		}
		return a[i].minute < a[j].minute
	})
	out := []string{}
	for _, c := range a {
		out = append(out, fmt.Sprintf("%d %s:%s", c.minute, c.track, c.name))
	}
	return out
}
