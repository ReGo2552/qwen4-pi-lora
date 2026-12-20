package main

import (
	"strconv"
	"strings"
)

func shadowBox(source string) string {
	rows := linesOf(source)
	if len(rows) == 0 {
		return "invalid"
	}
	out := []string{}
	for _, row := range rows {
		if len(row) != len(rows[0]) || row == "" {
			return "invalid"
		}
		top := byte('0')
		a := []int{}
		for j := 0; j < len(row); j++ {
			c := row[j]
			if c < '0' || c > '9' {
				return "invalid"
			}
			if c >= top {
				a = append(a, j+1)
				top = c
			}
		}
		s := printNums(a)
		if s == "" {
			s = "none"
		}
		out = append(out, s)
	}
	return strings.Join(out, "\n")
}

func printNums(vals []int) string {
	words := make([]string, len(vals))
	for i, n := range vals {
		words[i] = strconv.Itoa(n)
	}
	return strings.Join(words, " ")
}

func linesOf(text string) []string {
	text = strings.TrimSpace(text)
	if text == "" {
		return nil
	}
	return strings.Split(strings.ReplaceAll(text, "\r\n", "\n"), "\n")
}
