package main

import (
	"sort"
	"strconv"
	"strings"
)

func readSealGroups(raw string) []string {

	ls := records(raw)
	par := make([]int, len(ls))
	for i := range par {
		par[i] = i
	}
	root := func(x int) int {
		for x != par[x] {
			x = par[x]
		}
		return x
	}
	seen := map[string]int{}
	for i, l := range ls {
		for _, k := range strings.Fields(l) {
			if j, ok := seen[k]; ok {
				a, b := root(i), root(j)
				if a != b {
					par[max(a, b)] = min(a, b)
				}
			} else {
				seen[k] = i
			}
		}
	}
	groups := map[int][]int{}
	for i := range ls {
		r := par[i]
		groups[r] = append(groups[r], i+1)
	}
	var out []string
	for _, r := range sortedKeys(groups) {
		out = append(out, intList(groups[r]))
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

func sortedKeys[T any](items map[int]T) []int {
	keys := make([]int, 0, len(items))
	for k := range items {
		keys = append(keys, k)
	}
	sort.Ints(keys)
	return keys
}

func intList(ns []int) string {
	if len(ns) == 0 {
		return "-"
	}
	parts := make([]string, 0, len(ns))
	for _, n := range ns {
		parts = append(parts, strconv.Itoa(n))
	}
	return strings.Join(parts, ",")
}
