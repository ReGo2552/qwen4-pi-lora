package main

import (
	"fmt"
	"strconv"
	"strings"
)

func FoldPoint(input string) (string, error) {

	p := strings.Split(input, "|")
	if len(p) != 3 {
		return "", fmt.Errorf("width | folds | point required")
	}
	num := func(s string) (int, error) { return strconv.Atoi(strings.TrimSpace(s)) }
	w, e := num(p[0])
	x, f := num(p[2])
	if e != nil || f != nil || w < 1 || w > 100000 || x < 0 || x > w {
		return "", fmt.Errorf("bad strip")
	}
	for _, s := range strings.Fields(p[1]) {
		c, e := num(s)
		if e != nil || c < (w+1)/2 || c >= w {
			return "", fmt.Errorf("invalid crease")
		}
		if x > c {
			x = x - c
		}
		w = c
	}
	return strconv.Itoa(x), nil
}
