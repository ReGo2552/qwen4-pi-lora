package main

import (
	"sort"
	"strconv"
	"strings"
)

func duetPulses(source string) string {
	p := strings.Split(strings.ReplaceAll(source, "\r\n", "\n"), "\n")
	if len(p) != 3 {
		return "invalid"
	}
	k, e := strconv.Atoi(strings.TrimSpace(p[0]))
	if e != nil || k < 0 {
		return "invalid"
	}
	a, b := numbers(p[1]), numbers(p[2])
	if len(a) != len(strings.Fields(p[1])) || len(b) != len(strings.Fields(p[2])) || !sort.IntsAreSorted(a) || !sort.IntsAreSorted(b) {
		return "invalid"
	}
	i, j, n := 0, 0, 0
	for i < len(a) && j < len(b) {
		if a[i]+k <= b[j] {
			i++
		} else if b[j]+k < a[i] {
			j++
		} else {
			i++
			j++
			n++
		}
	}
	return strconv.Itoa(n)
}

func numbers(text string) []int {
	vals := []int{}
	for _, s := range strings.Fields(text) {
		n, err := strconv.Atoi(s)
		if err == nil {
			vals = append(vals, n)
		}
	}
	return vals
}
