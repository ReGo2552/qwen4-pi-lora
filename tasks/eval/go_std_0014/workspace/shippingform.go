package main

import (
	"fmt"
	"net/http"
	"strings"
)

func normalizeLabels(ids []string) []string {
	seen := map[string]bool{}
	var rows []string
	for _, s := range ids {
		x := strings.TrimSpace(s)
		if x == "" || seen[x] {
			continue
		}
		seen[x] = true
		rows = append(rows, x)
	}
	return rows
}
func NewHandler() http.Handler {
	m := http.NewServeMux()
	m.HandleFunc("POST /labels", func(w http.ResponseWriter, r *http.Request) {
		if e := r.ParseForm(); e != nil {
			http.Error(w, "no labels", 400)
			return
		}
		rows := normalizeLabels(r.Form["id"])
		if len(rows) == 0 {
			http.Error(w, "no labels", 400)
			return
		}
		for _, x := range rows {
			fmt.Fprintln(w, x)
		}
	})
	return m
}
