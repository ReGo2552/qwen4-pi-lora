package main

import (
	"fmt"
	"strconv"
	"strings"
)

func readIndexRings(raw string) []string {

	ls := records(raw)
	if len(ls) == 0 {
		return nil
	}
	h := numbers(ls[0])
	if len(h) != 1 || h[0] < 2 || h[0] > 6 {
		return nil
	}
	width := h[0]
	period := 1 << width
	last := -1
	var out []string
	for _, l := range ls[1:] {
		for _, word := range strings.Fields(l) {
			if len(word) != width {
				continue
			}
			value, bit := 0, 0
			ok := true
			for _, ch := range word {
				if ch != '0' && ch != '1' {
					ok = false
					break
				}
				bit = int(ch - '0')
				value = 2*value + bit
			}
			if !ok {
				continue
			}
			kind := "skip"
			switch {
			case last < 0:
				kind = "start"
			case last == value:
				kind = "="
			case (last+1)%period == value:
				kind = "+"
			case (last+period-1)%period == value:
				kind = "-"
			}
			if kind != "skip" {
				last = value
			}
			out = append(out, fmt.Sprintf("%d:%s", value, kind))
		}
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
