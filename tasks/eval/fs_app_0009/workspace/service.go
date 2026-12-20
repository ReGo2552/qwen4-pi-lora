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

	mux.HandleFunc("POST /api/duration", func(w http.ResponseWriter, r *http.Request) {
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
		_ = json.NewEncoder(w).Encode(map[string][]string{"summary": rows})
	})

}
func evaluate(p map[string]string) []string {
	count, sum := 0, 0
	for _, s := range strings.Split(p["lines"], "\n") {
		s = strings.TrimSpace(s)
		a, b, ok := strings.Cut(s, ":")
		if !ok || len(b) != 2 || b[0] < '0' || b[0] > '9' || b[1] < '0' || b[1] > '9' {
			continue
		}
		m, e := strconv.Atoi(a)
		sec, f := strconv.Atoi(b)
		if e != nil || f != nil || m < 0 || sec < 0 || sec > 59 {
			continue
		}
		count++
		sum += m*60 + sec
	}
	return []string{fmt.Sprintf("tracks=%d", count), fmt.Sprintf("%d:%02d:%02d", sum/3600, sum/60, sum%60)}
}
