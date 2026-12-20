package main

import (
	"fmt"
	"strconv"
	"strings"
)

func DialDelta(input string) (string, error) {

	f := strings.Fields(input)
	if len(f) != 2 {
		return "", fmt.Errorf("two readings required")
	}
	a, e := strconv.Atoi(f[0])
	b, d := strconv.Atoi(f[1])
	if e != nil || d != nil || a < 0 || a >= 360 || b < 0 || b >= 360 {
		return "", fmt.Errorf("invalid scale")
	}
	delta := (b - a + 360) % 360
	if delta >= 180 {
		delta -= 360
	}
	return strconv.Itoa(delta), nil
}
