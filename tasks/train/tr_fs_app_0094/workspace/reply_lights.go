package main

import (
	"sort"
	"strings"
)

func readReplyLights(raw string) []string {

	active := map[string]bool{}
	last := map[string]int{}
	for i, l := range records(raw) {
		p := strings.Fields(l)
		if len(p) != 2 {
			continue
		}
		v, ok := active[p[1]]
		switch {
		case p[0] == "ask", p[0] == "reopen" && ok && !v:
			active[p[1]] = true
			last[p[1]] = i
		case p[0] == "answer" && v:
			active[p[1]] = false
		}
	}
	var names []string
	for k, on := range active {
		if on {
			names = append(names, k)
		}
	}
	sort.Slice(names, func(i, j int) bool { return last[names[i]] < last[names[j]] })
	return names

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
