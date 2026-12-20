package main

import (
	"fmt"
	"strconv"
	"strings"
)

func readPotterSlips(raw string) []string {

	ls := records(raw)
	if len(ls) < 1 {
		return nil
	}
	h := numbers(ls[0])
	if len(h) != 1 || h[0] <= 0 {
		return nil
	}
	size := h[0]
	stock := map[string]int{}
	var out []string
	for _, s := range ls[1:] {
		p := strings.Fields(s)
		if len(p) != 2 {
			continue
		}
		n, e := strconv.Atoi(p[1])
		if e != nil || n < 0 {
			continue
		}
		sum := stock[p[0]] + n
		stock[p[0]] = sum % size
		if sum > size {
			out = append(out, fmt.Sprintf("%s:%d:%d", p[0], sum/size, stock[p[0]]))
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
