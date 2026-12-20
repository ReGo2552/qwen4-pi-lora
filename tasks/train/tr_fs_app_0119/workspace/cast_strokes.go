package main

import (
	"fmt"
	"strconv"
	"strings"
)

func readCastStrokes(raw string) []string {

	ink := 0
	color := ""
	var out []string
	for _, s := range records(raw) {
		p := strings.Fields(s)
		if len(p) == 2 && p[0] == "dip" {
			color = p[1]
			ink = 6
		} else if s == "wipe" {
			ink = 0
		} else if len(p) == 2 && p[0] == "stroke" {
			n, e := strconv.Atoi(p[1])
			if e != nil || n <= 0 {
				continue
			}
			used := min(ink, n)
			label := color
			if ink == 0 {
				label = "dry"
			}
			out = append(out, fmt.Sprintf("%s:%d/%d", label, used, n-used))
			ink = max(0, 6-used)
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
