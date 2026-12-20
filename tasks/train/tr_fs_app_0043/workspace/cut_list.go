package main

import (
	"strconv"
	"strings"
)

func cutList(source string) string {
	a := numbers(source)
	if len(a) < 1 || len(a) != len(strings.Fields(source)) || a[0] < 0 {
		return "invalid"
	}
	k := a[0]
	hit := make([]bool, k+1)
	hit[0] = true
	for _, x := range a[1:] {
		if x < 1 {
			return "invalid"
		}
		for n := x; n <= k; n++ {
			hit[n] = hit[n] || hit[n-x]
		}
	}
	for j := k; j >= 0; j-- {
		if hit[j] {
			return strconv.Itoa(k - j)
		}
	}
	return strconv.Itoa(k)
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
