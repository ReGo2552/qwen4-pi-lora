package main

import (
	"strconv"
	"strings"
)

func tuningFork(source string) string {
	p := numbers(source)
	if len(p) != 2 || len(strings.Fields(source)) != 2 || p[0] < 1 || p[1] < 1 {
		return "invalid"
	}
	n := p[0] % p[1]
	if 2*n >= p[1] {
		n -= p[1]
	}
	return strconv.Itoa(n)
}

func numbers(text string) []int {
	vals := []int{}
	for _, s := range strings.Fields(text) {
		n, err := strconv.Atoi(s)
		if err == nil {
			vals = append(vals, n)
		}
	}
	return vals
}
