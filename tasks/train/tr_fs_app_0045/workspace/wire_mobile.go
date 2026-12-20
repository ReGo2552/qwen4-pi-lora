package main

import (
	"strconv"
	"strings"
)

func wireMobile(source string) string {
	r := []rune(strings.TrimSpace(source))
	i := 0
	var parse func() (int, bool)
	parse = func() (int, bool) {
		sum, count := 0, 0
		for i < len(r) && r[i] != ')' {
			c := r[i]
			i++
			if c >= '1' && c <= '9' {
				sum += int(c - '0')
				count++
				continue
			}
			if c != '(' {
				return 0, false
			}
			v, ok := parse()
			if !ok || i >= len(r) || r[i] != ')' {
				return 0, false
			}
			i++
			if i < len(r) && r[i] == '*' {
				i++
				if i >= len(r) || r[i] < '1' || r[i] > '9' {
					return 0, false
				}
				v += int(r[i] - '0')
				i++
			}
			sum += v
			count++
		}
		return sum, count > 0
	}
	n, ok := parse()
	if !ok || i != len(r) {
		return "invalid"
	}
	return strconv.Itoa(n)
}
