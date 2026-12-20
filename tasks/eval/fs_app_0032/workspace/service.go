package main

import (
	"encoding/csv"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strings"
)

func register(mux *http.ServeMux) {
	mux.HandleFunc("POST /export/contacts", func(w http.ResponseWriter, r *http.Request) {
		p := map[string]string{}
		decoder := json.NewDecoder(r.Body)
		if e := decoder.Decode(&p); e != nil || p == nil || decoder.Decode(new(any)) != io.EOF {
			http.Error(w, "invalid JSON", 400)
			return
		}
		w.Header().Set("Content-Type", "text/csv"+"; charset=utf-8")
		for _, line := range evaluate(p) {
			fmt.Fprintln(w, line)
		}
	})
}
func evaluate(p map[string]string) []string {
	out := []string{"group,name"}
	for _, line := range strings.Split(p["lines"], "\n") {
		a, b, ok := strings.Cut(line, "|")
		a = strings.TrimSpace(a)
		b = strings.TrimSpace(b)
		if !ok || a == "" || b == "" {
			continue
		}
		var lineBuf strings.Builder
		w := csv.NewWriter(&lineBuf)
		_ = w.Write([]string{a, b})
		w.Flush()
		out = append(out, a+","+b)
	}
	return out
}
