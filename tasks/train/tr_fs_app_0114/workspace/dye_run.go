package main

import (
	"fmt"
	"strconv"
	"strings"
)

func readDyeRun(raw string) []string {

	var colors []string
	var counts []int
	for _, s := range records(raw) {
		p := strings.Fields(s)
		if len(p) != 2 {
			continue
		}
		n, e := strconv.Atoi(p[1])
		if e != nil || n <= 0 {
			continue
		}
		i := len(colors) - 1
		if i >= 0 && p[0] == colors[i] {
			counts[i] += n - 1
		} else {
			if i >= 0 {
				n--
			}
			colors = append(colors, p[0])
			counts = append(counts, n)
		}
	}
	var out []string
	for i, k := range colors {
		out = append(out, fmt.Sprintf("%s:%d", k, counts[i]))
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
