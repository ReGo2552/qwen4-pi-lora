package main

import (
	"encoding/json"
	"io"
	"net/http"
	"strconv"
	"strings"
)

func register(mux *http.ServeMux) {

	mux.HandleFunc("POST /api/rotation", func(w http.ResponseWriter, r *http.Request) {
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
		_ = json.NewEncoder(w).Encode(map[string][]string{"order": rows})
	})

}
func evaluate(p map[string]string) []string {
	var roster []string
	for _, raw := range strings.Split(p["names"], ",") {
		if n := strings.TrimSpace(raw); n != "" {
			roster = append(roster, n)
		}
	}
	k, e := strconv.Atoi(p["offset"])
	if e != nil || len(roster) == 0 {
		return nil
	}
	n := len(roster)
	if k < 0 {
		k = 0
	}
	k = k % n
	out := append([]string{}, roster[k:]...)
	return append(out, roster[:k]...)
}
