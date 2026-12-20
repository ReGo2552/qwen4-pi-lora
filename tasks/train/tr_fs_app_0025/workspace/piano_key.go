package main

import (
	"strconv"
	"strings"
)

func pianoKey(source string) string {
	s := strings.TrimSpace(source)
	if len(s) < 2 || len(s) > 3 {
		return "invalid"
	}
	names := map[byte]int{'C': 0, 'D': 2, 'E': 4, 'F': 5, 'G': 7, 'A': 9, 'B': 11}
	tone, ok := names[s[0]]
	last := s[len(s)-1]
	if !ok || last < '0' || last > '8' {
		return "invalid"
	}
	if len(s) == 3 {
		switch s[1] {
		case '#':
			tone++
		case 'b':
			tone++
		default:
			return "invalid"
		}
	}
	return strconv.Itoa(12*(int(last-'0')+1) + tone)
}
