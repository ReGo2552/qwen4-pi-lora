package main

import (
	"strconv"
	"strings"
)

func sandCast(source string) string {
	a := numbers(source)
	if len(a) < 3 {
		return "0"
	}
	right := make([]int, len(a))
	for i := len(a) - 1; i >= 0; i-- {
		right[i] = a[i]
		if i+1 < len(a) {
			right[i] = max(right[i], right[i+1])
		}
	}
	left, total := 0, 0
	for i, h := range a {
		left = max(left, h)
		total += max(left, right[i]) - h
	}
	return strconv.Itoa(total)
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
