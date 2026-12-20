package main

import (
	"strconv"
	"strings"
)

func horizonVanish(source string) string {
	p := linesOf(source)
	if len(p) != 2 {
		return "invalid"
	}
	a, b := numbers(p[0]), numbers(p[1])
	if len(a) != 3 || len(b) != 3 || len(strings.Fields(p[0])) != 3 || len(strings.Fields(p[1])) != 3 || (a[0] == 0 && a[1] == 0) || (b[0] == 0 && b[1] == 0) {
		return "invalid"
	}
	if a[0]*b[1] != a[1]*b[0] {
		return "cross"
	}
	if a[0]*b[2] == a[2]*b[0] || a[1]*b[2] == a[2]*b[1] {
		return "same"
	}
	return "parallel"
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

func linesOf(text string) []string {
	text = strings.TrimSpace(text)
	if text == "" {
		return nil
	}
	return strings.Split(strings.ReplaceAll(text, "\r\n", "\n"), "\n")
}
