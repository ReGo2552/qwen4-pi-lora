package main

import (
	"fmt"
	"strconv"
	"strings"
)

func readFloorStops(raw string) []string {

	v := numbers(raw)
	if len(v) == 0 {
		return nil
	}
	cur, sign, sum := v[0], 0, 0
	var out []string
	for _, n := range v[1:] {
		delta := n - cur
		if delta == 0 {
			sign = 0
			continue
		}
		next := 1
		if delta < 0 {
			next = -1
			delta = -delta
		}
		if sign != 0 && next != sign {
			out = append(out, strconv.Itoa(cur))
		}
		sum += delta
		cur = n
		sign = next
	}
	return append(out, fmt.Sprintf("distance:%d", sum))

}

func numbers(s string) []int {
	var out []int
	for _, p := range strings.Fields(s) {
		if value, err := strconv.Atoi(p); err == nil {
			out = append(out, value)
		}
	}
	return out
}
