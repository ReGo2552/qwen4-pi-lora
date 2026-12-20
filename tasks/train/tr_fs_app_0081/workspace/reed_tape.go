package main

import (
	"sort"
	"strconv"
	"strings"
)

func readReedTape(raw string) []string {

	points := map[int]string{}
	for _, line := range records(raw) {
		f := strings.Fields(line)
		if len(f) != 2 {
			continue
		}
		x, e := strconv.Atoi(f[0])
		if e == nil {
			points[x] = f[1]
		}
	}
	xs := sortedKeys(points)
	sums := map[string]int{}
	for i := 1; i < len(xs); i++ {
		color := points[xs[i]]
		sums[color] += xs[i] - xs[i-1]
	}
	return counters(sums)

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
