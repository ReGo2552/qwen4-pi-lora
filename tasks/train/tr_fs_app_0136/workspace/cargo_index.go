package main

import (
	"fmt"
	"strconv"
	"strings"
)

func readCargoIndex(raw string) []string {

	ls := records(raw)
	if len(ls) == 0 {
		return nil
	}
	cap := numbers(ls[0])
	if len(cap) != 2 {
		return nil
	}
	f, r := 0, 0
	var out []string
	for _, s := range ls[1:] {
		p := numbers(s)
		if len(p) != 2 || p[0] < 0 || p[1] < 0 {
			continue
		}
		decision := "no"
		if f+p[0] <= cap[0] && p[1] <= cap[1] {
			f += p[0]
			r += p[1]
			decision = "ok"
		}
		out = append(out, fmt.Sprintf("%s %d,%d", decision, f, r))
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
