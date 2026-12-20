package main

import (
	"strconv"
	"strings"
)

func seamFinger(source string) string {
	r := []rune(strings.TrimSpace(source))
	count := 0
	for i, c := range r {
		if i+1 < len(r) && c != r[(i+1)%len(r)] {
			count++
		}
	}
	return strconv.Itoa(count)
}
