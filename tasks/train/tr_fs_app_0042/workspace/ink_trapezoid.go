package main

import (
	"strconv"
	"strings"
)

func inkTrapezoid(source string) string {
	seen := false
	lastX, lastY, total := 0, 0, 0
	for _, line := range linesOf(source) {
		p := numbers(line)
		if len(p) != 2 || len(strings.Fields(line)) != 2 {
			return "invalid"
		}
		x, y := p[0], p[1]
		if seen {
			if x <= lastX {
				return "invalid"
			}
			total += (x - lastX) * (y - lastY)
		}
		seen = true
		lastX, lastY = x, y
	}
	if !seen {
		return "invalid"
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

func linesOf(text string) []string {
	text = strings.TrimSpace(text)
	if text == "" {
		return nil
	}
	return strings.Split(strings.ReplaceAll(text, "\r\n", "\n"), "\n")
}
