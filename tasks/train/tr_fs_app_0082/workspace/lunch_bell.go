package main

import (
	"fmt"
	"strconv"
	"strings"
)

func readLunchBell(raw string) []string {

	type group struct {
		name         string
		start, count int
	}
	var groups []group
	active := map[string]int{}
	for _, line := range records(raw) {
		f := strings.Fields(line)
		if len(f) != 2 {
			continue
		}
		stamp, e := strconv.Atoi(f[1])
		if e != nil {
			continue
		}
		i, ok := active[f[0]]
		if !ok || stamp-groups[i].start >= 3 {
			i = len(groups)
			active[f[0]] = i
			groups = append(groups, group{name: f[0], start: stamp})
		}
		groups[i].count++
	}
	var out []string
	for _, g := range groups {
		out = append(out, fmt.Sprintf("%s:%d:%d", g.name, g.start, g.count))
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
