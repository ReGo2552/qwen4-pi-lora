package main

import (
	"strconv"
	"strings"
)

func paperCabinet(source string) string {
	rows := [][2]int{}
	total := 0
	for _, s := range linesOf(source) {
		v := numbers(s)
		if len(v) != 2 || len(strings.Fields(s)) != 2 || v[0] < 0 || v[1] < 0 {
			return "none"
		}
		rows = append(rows, [2]int{v[0], v[1]})
		total += v[0]
	}
	at, best := -1, 0
	for i, v := range rows {
		spare := v[1] - total
		if spare >= 0 && (at < 0 || spare < best) {
			at = i
			best = spare
		}
	}
	if at < 0 {
		return "none"
	}
	return strconv.Itoa(at + 1)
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
