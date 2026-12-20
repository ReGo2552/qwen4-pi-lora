package main

import (
	"fmt"
	"strconv"
	"strings"
)

func TokenRadix(input string) (string, error) {

	v, e := strconv.Atoi(strings.TrimSpace(input))
	if e != nil || v < -1000000 || v > 1000000 {
		return "", fmt.Errorf("invalid count")
	}
	if v == 0 {
		return "0", nil
	}
	var rev []byte
	for v != 0 {
		r := v % (-2)
		v /= -2
		if r < 0 {
			r += 2
		}
		rev = append(rev, byte('0'+r))
	}
	for a, b := 0, len(rev)-1; a < b; a, b = a+1, b-1 {
		rev[a], rev[b] = rev[b], rev[a]
	}
	return string(rev), nil
}
