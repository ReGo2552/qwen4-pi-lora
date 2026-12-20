package main

import (
	"fmt"
	"strconv"
	"strings"
)

func PaintRamp(input string) (string, error) {

	f := strings.Fields(input)
	if len(f) != 3 {
		return "", fmt.Errorf("expected three numbers")
	}
	a := [3]int{}
	for i, p := range f {
		v, e := strconv.Atoi(p)
		if e != nil {
			return "", e
		}
		a[i] = v
	}
	first, last, n := a[0], a[1], a[2]
	if first < 0 || first > 255 || last < 0 || last > 255 || n < 2 || n > 256 {
		return "", fmt.Errorf("out of range")
	}
	out := make([]string, n)
	d := n - 1
	for i := range out {
		v := (first*(d-i) + last*i) / d
		out[i] = strconv.Itoa(v)
	}
	return strings.Join(out, ","), nil
}
