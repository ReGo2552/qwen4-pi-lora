package main

import (
	"strconv"
	"strings"
)

func readCartonPanels(raw string) []string {

	ls := records(raw)
	if len(ls) == 0 {
		return nil
	}
	target := numbers(ls[0])
	if len(target) != 2 {
		return nil
	}
	a, b := target[0], target[1]
	var v []int
	for _, s := range ls[1:] {
		v = append(v, numbers(s)...)
	}
	nA, nB := 0, 0
	for _, x := range v {
		if x == a {
			nA++
		}
		if x == b {
			nB++
		}
	}
	pairs := nA * nB
	if a == b {
		pairs = nA * nA / 2
	}
	return []string{strconv.Itoa(pairs)}

}

func records(s string) []string {
	var out []string
	for _, part := range strings.Split(strings.ReplaceAll(s, "\r\n", "\n"), "\n") {
		if val := strings.TrimSpace(part); val != "" {
			out = append(out, val)
		}
	}
	return out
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
