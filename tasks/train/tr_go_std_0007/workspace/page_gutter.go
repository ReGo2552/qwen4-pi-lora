package main

import (
	"fmt"
	"strconv"
	"strings"
)

func PrintGutter(input string) (string, error) {

	items := strings.Fields(input)
	if len(items) != 3 {
		return "", fmt.Errorf("three integers required")
	}
	n := [3]int{}
	for i, x := range items {
		v, e := strconv.Atoi(x)
		if e != nil || v < 0 || v > 100000 {
			return "", fmt.Errorf("invalid integer")
		}
		n[i] = v
	}
	w, g, page := n[0], n[1], n[2]
	if w < 1 || g >= w || page < 1 {
		return "", fmt.Errorf("out of range")
	}
	lo, hi := 0, w
	if page%2 == 1 {
		hi = w - g
	} else {
		lo = g
	}
	return fmt.Sprintf("%d:%d", lo, hi), nil
}
