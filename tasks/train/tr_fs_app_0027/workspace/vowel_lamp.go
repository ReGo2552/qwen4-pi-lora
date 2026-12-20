package main

import (
	"strconv"
	"strings"
)

func vowelLamp(source string) string {
	out := []int{}
	for _, w := range strings.Fields(source) {
		prev := false
		n := 0
		for _, c := range strings.ToLower(w) {
			on := strings.ContainsRune("aeiou", c)
			if on || prev {
				n++
			}
			prev = on
		}
		out = append(out, n)
	}
	return printNums(out)
}

func printNums(vals []int) string {
	words := make([]string, len(vals))
	for i, n := range vals {
		words[i] = strconv.Itoa(n)
	}
	return strings.Join(words, " ")
}
