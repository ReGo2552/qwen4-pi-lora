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

	mux.HandleFunc("POST /api/ranges", func(w http.ResponseWriter, r *http.Request) {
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
		_ = json.NewEncoder(w).Encode(map[string][]string{"labels": rows})
	})

}
func evaluate(p map[string]string) []string {
	seen := map[int]bool{}
	a := []int{}
	for _, v := range strings.Split(p["values"], ",") {
		n, e := strconv.Atoi(strings.TrimSpace(v))
		if e == nil {
			a = append(a, n)
			seen[n] = true
		}
	}
	sort.Ints(a)
	out := []string{}
	for i := 0; i < len(a); {
		j := i
		for j+1 < len(a) && a[j+1] == a[j]+1 {
			j++
		}
		row := strconv.Itoa(a[i])
		if j > i {
			row += ".." + strconv.Itoa(a[j])
		}
		out = append(out, row)
		i = j + 1
	}
	return out
}
