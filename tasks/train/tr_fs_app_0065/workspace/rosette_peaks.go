package main

import (
	"strconv"
	"strings"
)

func rosettePeaks(source string) string {
	v := numbers(source)
	if len(v) < 3 {
		return "none"
	}
	out := []int{}
	for i, x := range v {
		n := len(v)
		if x >= v[(i+n-1)%n] && x >= v[(i+1)%n] {
			out = append(out, i+1)
		}
	}
	if len(out) == 0 {
		return "none"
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
