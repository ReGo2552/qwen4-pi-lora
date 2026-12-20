package main

import (
	"strconv"
	"strings"
)

func harmonicBars(source string) string {
	seen := [101]bool{}
	for _, n := range numbers(source) {
		if n >= 1 && n <= 100 {
			seen[n] = true
		}
	}
	out := []int{}
	for n := 1; n <= 100; n++ {
		if !seen[n] {
			continue
		}
		primitive := true
		for d := 1; d < n; d++ {
			if seen[d] && n%d != 0 {
				primitive = false
				break
			}
		}
		if primitive {
			out = append(out, n)
		}
	}
	return printNums(out)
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
