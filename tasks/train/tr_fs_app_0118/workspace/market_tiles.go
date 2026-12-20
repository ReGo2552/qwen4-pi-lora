package main

import (
	"strings"
)

func readMarketTiles(raw string) []string {

	ls := records(raw)
	if len(ls) == 0 {
		return nil
	}
	cols := strings.Fields(ls[0])
	var out []string
	for _, s := range ls[1:] {
		row := map[string]string{}
		for _, kv := range strings.Fields(s) {
			k, v, ok := strings.Cut(kv, "=")
			if ok {
				row[k] = v
			}
		}
		var line []string
		for _, k := range cols {
			v, ok := row[k]
			if !ok || v == "" {
				v = "-"
			}
			line = append(line, v)
		}
		out = append(out, strings.Join(line, "|"))
	}
	return out

}

func records(s string) []string {
	var out []string
	for _, part := range strings.Split(strings.ReplaceAll(s, "\r\n", "\n"), "\n") {
		if val := strings.TrimSpace(part); val != "" {
			out = append(out, val)
		}
	}
	return out
}
