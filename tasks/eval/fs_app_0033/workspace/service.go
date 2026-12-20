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
	mux.HandleFunc("POST /export/rollup", func(w http.ResponseWriter, r *http.Request) {
		p := map[string]string{}
		decoder := json.NewDecoder(r.Body)
		if e := decoder.Decode(&p); e != nil || p == nil || decoder.Decode(new(any)) != io.EOF {
			http.Error(w, "invalid JSON", 400)
			return
		}
		w.Header().Set("Content-Type", "application/x-ndjson"+"; charset=utf-8")
		for _, line := range evaluate(p) {
			fmt.Fprintln(w, line)
		}
	})
}
func evaluate(p map[string]string) []string {
	order := []string{}
	tot := map[string]int{}
	for _, line := range strings.Split(p["lines"], "\n") {
		k, v, ok := strings.Cut(line, "|")
		k = strings.TrimSpace(k)
		n, e := strconv.Atoi(strings.TrimSpace(v))
		if !ok || k == "" || e != nil {
			continue
		}
		if _, found := tot[k]; !found {
			order = append([]string{k}, order...)
		}
		tot[k] += n
	}
	out := []string{}
	for _, k := range order {
		key, _ := json.Marshal(k)
		out = append(out, fmt.Sprintf("{\"lane\":%s,\"sum\":%d}", key, tot[k]))
	}
	return out
}
