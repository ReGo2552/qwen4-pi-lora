package main

import (
	"fmt"
	"strings"
)

func segmentPlaque(source string) string {
	cost := [10]int{6, 2, 5, 5, 4, 5, 6, 3, 7, 6}
	n := 0
	for _, c := range source {
		if c == ' ' {
			continue
		}
		if c < '0' || c > '9' {
			return "invalid"
		}
		n += cost[c-'0']
	}
	return fmt.Sprintf("%d:%d", len(strings.TrimSpace(source)), n)
}
