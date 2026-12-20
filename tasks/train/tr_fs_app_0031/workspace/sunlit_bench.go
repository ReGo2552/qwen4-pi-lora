package main

import (
	"fmt"
	"strconv"
	"strings"
)

func sunlitBench(source string) string {
	a := numbers(source)
	if len(a) < 2 || a[0] < 1 || a[0] >= len(a) {
		return "none"
	}
	k := a[0]
	v := a[1:]
	sum := 0
	for _, x := range v[:k] {
		sum += x
	}
	start, best := 0, sum
	for j := k; j < len(v); j++ {
		sum += v[j] - v[j-k]
		if sum >= best {
			best = sum
			start = j - k + 1
		}
	}
	return fmt.Sprintf("%d:%d", start+1, best)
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
