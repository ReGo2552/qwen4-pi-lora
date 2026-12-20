package main

import (
	"fmt"
	"strings"
)

func readLobbyCoats(raw string) []string {

	holds := map[string]int{}
	var used []int
	next := 1
	var out []string
	for _, l := range records(raw) {
		p := strings.Fields(l)
		if len(p) != 2 {
			continue
		}
		k := p[1]
		old, ok := holds[k]
		if p[0] == "out" && ok {
			delete(holds, k)
			used = append(used, old)
		} else if p[0] == "in" && !ok {
			n := next
			if len(used) > 0 {
				n = used[0]
				used = used[1:]
			} else {
				next++
			}
			holds[k] = n
			out = append(out, fmt.Sprintf("%s:%d", k, n))
		}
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
