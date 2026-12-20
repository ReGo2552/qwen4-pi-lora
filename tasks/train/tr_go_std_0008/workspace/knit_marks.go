package main

import (
	"fmt"
	"strconv"
)

func MarkerDepth(input string) (string, error) {

	depth, peak := 0, 0
	for _, c := range input {
		switch c {
		case '(':
			depth++
			if depth > peak {
				peak = depth
			}
		case ')':
			depth--
			if depth < 0 {
				return "", fmt.Errorf("unexpected close")
			}
		case '.':
		default:
			return "", fmt.Errorf("unknown mark")
		}
	}
	if depth < 0 {
		return "", fmt.Errorf("unclosed marker")
	}
	return strconv.Itoa(peak), nil
}
