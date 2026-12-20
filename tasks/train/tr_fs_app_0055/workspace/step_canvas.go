package main

import (
	"strconv"
	"strings"
)

func stepCanvas(source string) string {
	v := numbers(source)
	if len(v) != len(strings.Fields(source)) {
		return "invalid"
	}
	top := 0
	for _, h := range v {
		if h < 0 || h > 9 {
			return "invalid"
		}
		top = max(top, h)
	}
	rows := []string{}
	for y := top; y >= 1; y-- {
		var line strings.Builder
		for _, h := range v {
			if h > y {
				line.WriteByte('#')
			} else {
				line.WriteByte('.')
			}
		}
		rows = append(rows, line.String())
	}
	return strings.Join(rows, "\n")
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
