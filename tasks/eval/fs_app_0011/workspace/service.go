package main

import (
	"encoding/csv"
	"encoding/json"
	"io"
	"net/http"
	"strings"
)

func register(mux *http.ServeMux) {

	mux.HandleFunc("POST /api/badges", func(w http.ResponseWriter, r *http.Request) {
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
	r := csv.NewReader(strings.NewReader(p["data"]))
	r.FieldsPerRecord = -1
	out := []string{}
	for {
		row, e := r.Read()
		if e == io.EOF {
			break
		}
		if e != nil || len(row) != 2 {
			continue
		}
		group, name := strings.TrimSpace(row[0]), strings.TrimSpace(row[1])
		if group != "" && name != "" {
			out = append(out, name+" / "+group)
		}
	}
	return out
}
