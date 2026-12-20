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

	mux.HandleFunc("POST /api/histogram", func(w http.ResponseWriter, r *http.Request) {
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
		_ = json.NewEncoder(w).Encode(map[string][]string{"bins": rows})
	})

}
func evaluate(p map[string]string) []string {
	bins := [3]int{}
	for _, s := range strings.Split(p["values"], ",") {
		n, e := strconv.Atoi(strings.TrimSpace(s))
		if e != nil || n < 0 || n > 100 {
			continue
		}
		switch {
		case n < 40:
			bins[0]++
		case n <= 70:
			bins[1]++
		default:
			bins[2]++
		}
	}
	return []string{fmt.Sprintf("low=%d", bins[0]), fmt.Sprintf("mid=%d", bins[1]), fmt.Sprintf("high=%d", bins[2])}
}
