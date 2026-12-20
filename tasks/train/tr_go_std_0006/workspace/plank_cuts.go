package main

import (
	"fmt"
	"strconv"
	"strings"
)

func Offcut(input string) (string, error) {

	left, right, ok := strings.Cut(input, "|")
	if !ok {
		return "", fmt.Errorf("missing |")
	}
	parse := func(s string) ([]int, error) {
		var a []int
		for _, p := range strings.Fields(s) {
			v, e := strconv.Atoi(p)
			if e != nil || v < 0 || v > 1000000 {
				return nil, fmt.Errorf("invalid length")
			}
			a = append(a, v)
		}
		return a, nil
	}
	settings, e := parse(left)
	if e != nil || len(settings) != 2 || settings[0] == 0 {
		return "", fmt.Errorf("invalid stock or kerf")
	}
	parts, e := parse(right)
	if e != nil || len(parts) == 0 {
		return "", fmt.Errorf("empty parts")
	}
	remaining := settings[0]
	for i, p := range parts {
		if p == 0 {
			return "", fmt.Errorf("zero cut")
		}
		if i >= 0 {
			remaining -= settings[1]
		}
		remaining -= p
		if remaining < 0 {
			return "", fmt.Errorf("stock exhausted")
		}
	}
	return strconv.Itoa(remaining), nil
}
