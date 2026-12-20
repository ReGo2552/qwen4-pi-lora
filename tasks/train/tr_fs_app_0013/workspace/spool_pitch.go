package main

import (
	"strconv"
	"strings"
)

func spoolPitch(source string) string {
	a := numbers(source)
	if len(a) == 0 || a[0] <= 0 || len(a) != len(strings.Fields(source)) {
		return "invalid"
	}
	mod := a[0]
	total := 0
	for i, x := range a[1:] {
		if x < 0 || x >= mod {
			return "invalid"
		}
		if i > 0 {
			diff := x - a[i]
			if diff <= 0 {
				diff += mod
			}
			total += diff
		}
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
