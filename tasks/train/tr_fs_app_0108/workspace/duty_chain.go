package main

import (
	"sort"
	"strings"
)

func readDutyChain(raw string) []string {

	parent := map[string]string{}
	for _, s := range records(raw) {
		p := strings.Fields(s)
		if len(p) == 2 {
			parent[p[0]] = p[1]
		}
	}
	var out []string
	for k := range parent {
		seen := map[string]bool{}
		cur := k
		for {
			if seen[cur] {
				cur = "loop"
				break
			}
			seen[cur] = true
			n, ok := parent[cur]
			if !ok || n == "-" {
				cur = k
				break
			}
			cur = n
		}
		out = append(out, k+":"+cur)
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
