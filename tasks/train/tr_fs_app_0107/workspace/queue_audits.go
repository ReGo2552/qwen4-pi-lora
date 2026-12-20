package main

import (
	"strconv"
	"strings"
)

func readQueueAudits(raw string) []string {

	ls := records(raw)
	if len(ls) == 0 {
		return nil
	}
	pos := map[string]int{}
	for i, k := range strings.Fields(ls[0]) {
		pos[k] = i
	}
	var out []string
	for _, s := range ls[1:] {
		var seq []int
		for _, k := range strings.Fields(s) {
			if n, ok := pos[k]; ok {
				seq = append(seq, n)
			}
		}
		sum := 0
		for i, a := range seq {
			for _, b := range seq[i+1:] {
				if a < b {
					sum++
				}
			}
		}
		out = append(out, strconv.Itoa(sum))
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
