package main

import (
	"strconv"
	"strings"
)

func readPacketKnots(raw string) []string {

	ls := records(raw)
	if len(ls) == 0 {
		return nil
	}
	a := numbers(ls[0])
	if len(a) != 1 {
		return nil
	}
	left := a[0]
	var out []string
	for _, l := range ls[1:] {
		v := numbers(l)
		if len(v) == 0 {
			continue
		}
		need := len(v)
		for _, x := range v {
			need += x
		}
		kind := "held"
		if need <= left {
			left -= need
			kind = "bound"
		}
		out = append(out, kind+":"+strconv.Itoa(left))
	}
	return out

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
