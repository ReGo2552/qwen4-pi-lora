package main

import (
	"fmt"
	"strconv"
	"strings"
)

func readPressSprings(raw string) []string {

	ls := records(raw)
	if len(ls) == 0 {
		return nil
	}
	p := numbers(ls[0])
	if len(p) != 2 || p[0] >= p[1] {
		return nil
	}
	up := false
	idx := 0
	var out []string
	for _, l := range ls[1:] {
		for _, n := range numbers(l) {
			idx++
			if !up && n >= p[1] {
				up = true
				out = append(out, fmt.Sprintf("%d:high", idx))
			} else if up && n < p[0] {
				up = false
				out = append(out, fmt.Sprintf("%d:low", idx))
			}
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

func numbers(s string) []int {
	var out []int
	for _, p := range strings.Fields(s) {
		if value, err := strconv.Atoi(p); err == nil {
			out = append(out, value)
		}
	}
	return out
}
