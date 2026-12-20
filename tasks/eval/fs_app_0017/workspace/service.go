package main

import (
	"encoding/json"
	"io"
	"net/http"
	"sort"
	"strconv"
	"strings"
)

func register(mux *http.ServeMux) {

	mux.HandleFunc("POST /api/stock", func(w http.ResponseWriter, r *http.Request) {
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
		_ = json.NewEncoder(w).Encode(map[string][]string{"balance": rows})
	})

}
func evaluate(p map[string]string) []string {
	m := map[string]int{}
	for _, r := range strings.Split(p["lines"], "\n") {
		f := strings.Fields(r)
		if len(f) != 2 {
			continue
		}
		v, e := strconv.Atoi(f[1])
		if e == nil {
			m[f[0]] = v
		}
	}
	keys := []string{}
	for k, v := range m {
		if v != 0 {
			keys = append(keys, k)
		}
	}
	sort.Strings(keys)
	for i, k := range keys {
		keys[i] = k + "=" + strconv.Itoa(m[k])
	}
	return keys
}
