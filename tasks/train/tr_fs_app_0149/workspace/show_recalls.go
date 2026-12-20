package main

import (
	"strings"
)

func readShowRecalls(raw string) []string {

	ls := records(raw)
	var out []string
	for i := 1; i < len(ls); i++ {
		seen := map[string]bool{}
		for _, k := range strings.Fields(ls[i]) {
			seen[k] = true
		}
		var missing []string
		for _, k := range strings.Fields(ls[i-1]) {
			if !seen[k] {
				missing = append(missing, k)
			}
		}
		v := strings.Join(missing, ",")
		if v == "" {
			v = "-"
		}
		out = append(out, v)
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
