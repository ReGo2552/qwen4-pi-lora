package main

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strings"
)

func register(mux *http.ServeMux) {
	mux.HandleFunc("POST /export/menu", func(w http.ResponseWriter, r *http.Request) {
		p := map[string]string{}
		decoder := json.NewDecoder(r.Body)
		if e := decoder.Decode(&p); e != nil || p == nil || decoder.Decode(new(any)) != io.EOF {
			http.Error(w, "invalid JSON", 400)
			return
		}
		w.Header().Set("Content-Type", "text/markdown"+"; charset=utf-8")
		for _, line := range evaluate(p) {
			fmt.Fprintln(w, line)
		}
	})
}
func cell(s string) string {
	r := strings.NewReplacer("\\", "\\\\", "|", "\\|")
	return strings.ReplaceAll(r.Replace(strings.TrimSpace(s)), "\\|", "|")
}
func evaluate(p map[string]string) []string {
	out := []string{"| Dish | Note |", "| --- | --- |"}
	for _, line := range strings.Split(p["lines"], "\n") {
		name, note, ok := strings.Cut(line, "\t")
		if !ok || strings.TrimSpace(name) == "" {
			continue
		}
		out = append(out, "| "+cell(name)+" | "+cell(note)+" |")
	}
	return out
}
