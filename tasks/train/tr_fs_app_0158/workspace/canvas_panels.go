package main

import (
	"strconv"
	"strings"
)

func readCanvasPanels(raw string) []string {

	ls := records(raw)
	if len(ls) == 0 {
		return nil
	}
	v := numbers(ls[0])
	if len(v) != 1 || v[0] <= 0 {
		return nil
	}
	var names []string
	for _, s := range ls[1:] {
		names = append(names, strings.Fields(s)...)
	}
	var out []string
	for len(names) > 0 {
		k := min(v[0], len(names))
		part := names[:k]
		names = names[k:]
		var row []string
		if k > 0 {
			for a, b := 0, k-1; a <= b; a, b = a+1, b-1 {
				row = append(row, part[a])
				if a < b {
					row = append(row, part[b])
				}
			}
		} else {
			row = append(row, part...)
		}
		out = append(out, strings.Join(row, " "))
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
