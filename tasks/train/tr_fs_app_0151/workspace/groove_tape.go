package main

import (
	"fmt"
	"sort"
	"strconv"
	"strings"
)

func readGrooveTape(raw string) []string {

	ls := records(raw)
	if len(ls) == 0 {
		return nil
	}
	p := numbers(ls[0])
	if len(p) != 1 || p[0] < 1 || p[0] > 1000 {
		return nil
	}
	d := make([]int, p[0]+1)
	for _, l := range ls[1:] {
		a := numbers(l)
		if len(a) != 2 || a[1] <= 0 {
			continue
		}
		lo, hi := max(0, a[0]), min(p[0], a[0]+a[1])
		if lo < hi {
			d[lo]++
			d[hi]--
		}
	}
	cur := 0
	hist := map[int]int{}
	for i := 0; i < p[0]; i++ {
		hist[cur]++
		cur += d[i]
	}
	var out []string
	for _, k := range sortedKeys(hist) {
		out = append(out, fmt.Sprintf("%d:%d", k, hist[k]))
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

func numbers(s string) []int {
	var out []int
	for _, p := range strings.Fields(s) {
		if value, err := strconv.Atoi(p); err == nil {
			out = append(out, value)
		}
	}
	return out
}

func sortedKeys[T any](items map[int]T) []int {
	keys := make([]int, 0, len(items))
	for k := range items {
		keys = append(keys, k)
	}
	sort.Ints(keys)
	return keys
}
