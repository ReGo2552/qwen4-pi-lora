package main

import (
	"sort"
	"strings"
)

func readRibbonKeys(raw string) []string {

	users := map[string]map[string]bool{}
	used := map[string]int{}
	for _, s := range records(raw) {
		p := strings.Fields(s)
		if len(p) < 1 {
			continue
		}
		m := users[p[0]]
		if m == nil {
			m = map[string]bool{}
			users[p[0]] = m
		}
		for _, k := range p[1:] {
			m[k] = true
			used[k]++
		}
	}
	var out []string
	for who, bits := range users {
		var own []string
		for k := range bits {
			if used[k] == 1 {
				own = append(own, k)
			}
		}
		sort.Strings(own)
		s := strings.Join(own, ",")
		if s == "" {
			s = "-"
		}
		out = append(out, who+":"+s)
	}
	sort.Strings(out)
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
