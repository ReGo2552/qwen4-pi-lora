package main

import (
	"strconv"
	"strings"
)

func readChoirBreaths(raw string) []string {

	ls := records(raw)
	if len(ls) == 0 {
		return nil
	}
	h := numbers(ls[0])
	if len(h) != 1 || h[0] <= 0 {
		return nil
	}
	var v []int
	for _, s := range ls[1:] {
		v = append(v, numbers(s)...)
	}
	ways := make([]int, len(v)+1)
	ways[0] = 1
	for i := 1; i <= len(v); i++ {
		total := 0
		for j := i - 1; j >= 0; j-- {
			total += v[j]
			if total >= h[0] {
				break
			}
			ways[i] += ways[j]
		}
	}
	return []string{strconv.Itoa(ways[len(v)])}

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
