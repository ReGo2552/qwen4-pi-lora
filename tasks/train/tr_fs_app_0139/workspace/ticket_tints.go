package main

import (
	"fmt"
	"strings"
)

func readTicketTints(raw string) []string {

	cur := map[string]string{}
	counts := map[string]int{}
	var out []string
	for _, s := range records(raw) {
		p := strings.Fields(s)
		if len(p) != 2 {
			continue
		}
		old, ok := cur[p[0]]
		if ok && old != p[1] {
			out = append(out, fmt.Sprintf("%s:%s->%s(%d)", p[0], old, p[1], counts[p[0]]+1))
			counts[p[0]]++
		}
		cur[p[0]] = p[1]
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
