package main

import (
	"strconv"
	"strings"
)

func acetateStack(source string) string {
	rows := linesOf(source)
	if len(rows) == 0 {
		return "invalid"
	}
	p := numbers(rows[0])
	if len(p) != 2 || len(strings.Fields(rows[0])) != 2 {
		return "invalid"
	}
	x, y := p[0], p[1]
	name := "paper"
	for _, s := range rows[1:] {
		f := strings.Fields(s)
		if len(f) != 5 {
			continue
		}
		a := numbers(strings.Join(f[1:], " "))
		if len(a) != 4 {
			continue
		}
		if x >= a[0] && x <= a[2] && y >= a[1] && y <= a[3] {
			name = f[0]
		}
	}
	return name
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
