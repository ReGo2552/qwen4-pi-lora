package main

import (
	"strconv"
	"strings"
)

func coloredSocks(source string) string {
	a := numbers(source)
	if len(a) < 1 || a[0] < 1 || len(a) != len(strings.Fields(source)) {
		return "none"
	}
	k := a[0]
	available, base, free := 0, 0, 0
	for _, c := range a[1:] {
		if c < 0 {
			return "none"
		}
		available += c / 2
		if c > 0 {
			base++
			free += c / 2
		}
	}
	if available < k {
		return "none"
	}
	cheap := min(k-1, free)
	return strconv.Itoa(base + 2*cheap + (k - 1 - cheap) + 1)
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
