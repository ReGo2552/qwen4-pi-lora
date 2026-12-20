package main

import (
	"sort"
	"strconv"
	"strings"
)

func readMuseumLeases(raw string) []string {

	type tally struct{ days, order int }
	booths := map[string]map[string]tally{}
	for i, line := range records(raw) {
		f := strings.Fields(line)
		if len(f) != 3 {
			continue
		}
		n, e := strconv.Atoi(f[2])
		if e != nil || n < 1 {
			continue
		}
		if booths[f[0]] == nil {
			booths[f[0]] = map[string]tally{}
		}
		x, ok := booths[f[0]][f[1]]
		if !ok {
			x.order = i
		}
		x.days = n
		booths[f[0]][f[1]] = x
	}
	var out []string
	for b, entries := range booths {
		best := ""
		for v, t := range entries {
			prev := entries[best]
			if best == "" || t.days > prev.days || t.days == prev.days && t.order < prev.order {
				best = v
			}
		}
		out = append(out, b+":"+best)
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
