package main

import (
	"slices"
	"sort"
	"strings"
)

func readTableFlights(raw string) []string {

	ls := records(raw)
	if len(ls) == 0 {
		return nil
	}
	steps := strings.Fields(ls[0])
	current := map[string]int{}
	for _, l := range ls[1:] {
		p := strings.Fields(l)
		if len(p) != 2 {
			continue
		}
		i := current[p[0]]
		if i < len(steps) && slices.Contains(steps, p[1]) {
			i++
		}
		current[p[0]] = i
	}
	var out []string
	for k, i := range current {
		v := "finish"
		if i < len(steps) {
			v = steps[i]
		}
		out = append(out, k+":"+v)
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
