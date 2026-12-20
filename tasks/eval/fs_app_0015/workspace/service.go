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

	mux.HandleFunc("POST /api/grades", func(w http.ResponseWriter, r *http.Request) {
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
		_ = json.NewEncoder(w).Encode(map[string][]string{"totals": rows})
	})

}
func evaluate(p map[string]string) []string {
	weighted, weights, count := 0, 0, 0
	for _, r := range strings.Split(p["lines"], "\n") {
		a, b, ok := strings.Cut(r, ":")
		v, e := strconv.Atoi(strings.TrimSpace(a))
		w, f := strconv.Atoi(strings.TrimSpace(b))
		if !ok || e != nil || f != nil || v < 0 || v > 100 || w <= 0 {
			continue
		}
		weighted += v * w
		weights++
		count++
	}
	if count == 0 {
		return nil
	}
	return []string{fmt.Sprintf("count=%d", count), fmt.Sprintf("mean=%.1f", float64(weighted)/float64(weights))}
}
