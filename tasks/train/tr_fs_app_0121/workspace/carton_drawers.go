package main

import (
	"strconv"
	"strings"
)

func readCartonDrawers(raw string) []string {

	ls := records(raw)
	if len(ls) == 0 {
		return nil
	}
	p := numbers(ls[0])
	if len(p) != 1 || p[0] < 1 {
		return nil
	}
	cap := p[0]
	used := 0
	var out []string
	for _, s := range ls[1:] {
		for _, n := range numbers(s) {
			if n <= 0 || n > cap {
				continue
			}
			if used+n >= cap {
				out = append(out, strconv.Itoa(used))
				used = 0
			}
			used += n
		}
	}
	if used > 0 {
		out = append(out, strconv.Itoa(used))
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
