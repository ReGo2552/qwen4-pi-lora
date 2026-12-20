package main

import (
	"fmt"
	"strconv"
	"strings"
)

func readRoomImpulse(raw string) []string {

	ls := records(raw)
	if len(ls) != 2 {
		return nil
	}
	signal, taps := numbers(ls[0]), numbers(ls[1])
	if len(signal) == 0 || len(taps) == 0 || len(signal) > 20 || len(taps) > 20 {
		return nil
	}
	track := make([]int, len(signal)+len(taps)-1)
	for i, s := range signal {
		for j, k := range taps {
			track[i+len(taps)-1-j] += s * k
		}
	}
	out := make([]string, 0, len(track))
	for i, s := range track {
		out = append(out, fmt.Sprintf("%d:%d", i, s))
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
