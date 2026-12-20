package main

import (
	"strconv"
	"strings"
)

func sightlineRank(source string) string {
	a := numbers(source)
	result := make([]int, len(a))
	next := []int{}
	for i := len(a) - 1; i >= 0; i-- {
		for len(next) > 0 && a[next[len(next)-1]] <= a[i] {
			next = next[:len(next)-1]
		}
		if len(next) > 0 {
			result[i] = next[len(next)-1] - i
		} else {
			result[i] = len(a) - 1 - i
		}
		next = append(next, i)
	}
	return printNums(result)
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
