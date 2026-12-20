package main

import (
	"strconv"
	"strings"
)

func modelCarts(source string) string {
	v := numbers(source)
	if len(v) != 4 || len(strings.Fields(source)) != 4 {
		return "invalid"
	}
	delta := v[2] - v[0]
	speed := v[1] - v[3]
	if delta == 0 {
		return "0"
	}
	if speed == 0 || delta/speed < 0 {
		return "never"
	}
	return strconv.Itoa(delta / speed)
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
