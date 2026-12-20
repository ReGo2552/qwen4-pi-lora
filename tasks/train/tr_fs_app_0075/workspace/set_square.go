package main

import (
	"sort"
	"strconv"
	"strings"
)

func setSquare(source string) string {
	a := numbers(source)
	if len(a) != 3 || len(strings.Fields(source)) != 3 {
		return "invalid"
	}
	sort.Ints(a)
	x, y, z := a[0], a[1], a[2]
	if x <= 0 || x+y < z {
		return "flat"
	}
	v := x*x + y*y - z*z
	if v == 0 {
		return "right"
	}
	if v > 0 {
		return "acute"
	}
	return "obtuse"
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
