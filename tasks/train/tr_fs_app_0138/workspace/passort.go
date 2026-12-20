package main

import (
	"sort"
	"strconv"
	"strings"
)

func readPassort(raw string) []string {

	type count struct{ up, down int }
	m := map[string]count{}
	for _, s := range records(raw) {
		p := strings.Fields(s)
		if len(p) != 2 || p[0] == p[1] {
			continue
		}
		k := min(p[0], p[1]) + "/" + max(p[0], p[1])
		x := m[k]
		if p[0] < p[1] {
			x.up++
		} else {
			x.down++
		}
		m[k] = x
	}
	pairs := map[string]int{}
	for k, v := range m {
		n := max(v.up, v.down)
		if n > 0 {
			pairs[k] = n
		}
	}
	return counters(pairs)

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

func counters(nums map[string]int) []string {
	keys := make([]string, 0, len(nums))
	for k := range nums {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	var out []string
	for _, k := range keys {
		out = append(out, k+"="+strconv.Itoa(nums[k]))
	}
	return out
}
