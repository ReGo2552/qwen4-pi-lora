package main

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strconv"
	"strings"
)

func register(mux *http.ServeMux) {

	mux.HandleFunc("POST /api/splits", func(w http.ResponseWriter, r *http.Request) {
		p := map[string]string{}
		decoder := json.NewDecoder(r.Body)
		if e := decoder.Decode(&p); e != nil || p == nil || decoder.Decode(new(any)) != io.EOF {
			http.Error(w, "invalid JSON", 400)
			return
		}
		rows := evaluate(p)
		if rows == nil {
			rows = []string{}
		}
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(map[string][]string{"legs": rows})
	})

}
func evaluate(p map[string]string) []string {
	last := 0
	out := []string{}
	for _, raw := range strings.Split(p["values"], ",") {
		n, e := strconv.Atoi(strings.TrimSpace(raw))
		if e != nil || n <= last {
			continue
		}
		out = append(out, fmt.Sprintf("%d:%d", len(out)+1, n-last))
		last = n
	}
	return out
}
