package main

import (
	"strconv"
	"strings"
)

func chordShape(source string) string {
	a := numbers(source)
	seen := [12]bool{}
	if len(a) < 1 || len(a) != len(strings.Fields(source)) {
		return "invalid"
	}
	bins := make([]int, 6)
	for _, v := range a {
		if v < 0 || v > 11 || seen[v] {
			return "invalid"
		}
		for j, ok := range seen {
			if ok {
				d := v - j
				if d < 0 {
					d = -d
				}
				d = min(d, 12-d)
				bins[d-1] = 1
			}
		}
		seen[v] = true
	}
	return printNums(bins)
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

func printNums(vals []int) string {
	words := make([]string, len(vals))
	for i, n := range vals {
		words[i] = strconv.Itoa(n)
	}
	return strings.Join(words, " ")
}
