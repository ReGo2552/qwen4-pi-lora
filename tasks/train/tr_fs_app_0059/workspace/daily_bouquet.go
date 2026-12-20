package main

import (
	"strconv"
	"strings"
)

func dailyBouquet(source string) string {
	a := numbers(source)
	if len(a) < 2 || a[0] < 1 || a[0] >= len(a) {
		return "none"
	}
	k := a[0]
	x := a[1:]
	best := -1
	for i := 0; i+k < len(x); i++ {
		day := 0
		for _, v := range x[i : i+k] {
			day = max(day, v)
		}
		if best < 0 || day < best {
			best = day
		}
	}
	return strconv.Itoa(best)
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
