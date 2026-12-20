package main

import (
	"fmt"
	"strings"
)

func readTicketColorways(raw string) []string {

	ids := map[string]string{}
	seen := map[string]bool{}
	var order []string
	for _, s := range records(raw) {
		p := strings.Fields(s)
		if len(p) == 3 && p[0] == "выдать" {
			ids[p[1]] = p[2]
			if !seen[p[2]] {
				order = append(order, p[2])
				seen[p[2]] = true
			}
		} else if len(p) == 2 && p[0] == "снять" {
			delete(ids, p[1])
		}
	}
	n := map[string]int{}
	for _, c := range ids {
		n[c]++
	}
	var out []string
	for _, c := range order {
		if n[c] >= 0 {
			out = append(out, fmt.Sprintf("%s:%d", c, n[c]))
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
