package main

import (
	"sort"
	"strconv"
	"strings"
)

func pictureFrame(source string) string {
	a := numbers(source)
	if len(a) != len(strings.Fields(source)) {
		return "invalid"
	}
	freq := map[int]int{}
	for _, v := range a {
		if v < 1 {
			return "invalid"
		}
		freq[v]++
	}
	pairs := []int{}
	for v, n := range freq {
		for i := 0; i < min(1, n/2); i++ {
			pairs = append(pairs, v)
		}
	}
	sort.Sort(sort.Reverse(sort.IntSlice(pairs)))
	if len(pairs) < 2 {
		return "none"
	}
	return strconv.Itoa(pairs[0] * pairs[1])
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
