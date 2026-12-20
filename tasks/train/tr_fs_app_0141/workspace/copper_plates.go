package main

import (
	"fmt"
	"strconv"
	"strings"
)

func readCopperPlates(raw string) []string {

	ls := records(raw)
	if len(ls) == 0 {
		return nil
	}
	h := numbers(ls[0])
	if len(h) != 1 || h[0] < 0 {
		return nil
	}
	var v []int
	for _, s := range ls[1:] {
		v = append(v, numbers(s)...)
	}
	var out []string
	for i := 0; i < len(v); {
		lo, hi := v[i], v[i]
		j := i + 1
		for j < len(v) {
			low, high := min(lo, v[j]), max(hi, v[j])
			if high-low >= h[0] {
				break
			}
			lo, hi = low, high
			j++
		}
		out = append(out, fmt.Sprintf("%d..%d:%d", lo, hi, j-i))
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
