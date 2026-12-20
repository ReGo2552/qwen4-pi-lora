package main

import (
	"fmt"
	"strconv"
	"strings"
)

func readSlideCues(raw string) []string {

	ls := records(raw)
	if len(ls) == 0 {
		return nil
	}
	p := numbers(ls[0])
	if len(p) != 1 || p[0] < 1 || p[0] > 500 {
		return nil
	}
	v := make([]int, p[0])
	for _, s := range ls[1:] {
		a := numbers(s)
		if len(a) != 2 {
			continue
		}
		for j := 0; j < min(a[0], len(v)); j++ {
			v[j] = max(0, a[1])
		}
	}
	var out []string
	for i := 0; i < len(v); {
		j := i + 1
		for j < len(v) && v[j] == v[i] {
			j++
		}
		out = append(out, fmt.Sprintf("%d..%d=%d", i+1, j, v[i]))
		i = j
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
