package main

import (
	"fmt"
	"slices"
	"strings"
)

func readGalleryRoute(raw string) []string {

	ls := records(raw)
	if len(ls) == 0 {
		return nil
	}
	route := strings.Fields(ls[0])
	n := len(route)
	if n == 0 {
		return nil
	}
	pos := 0
	var out []string
	for _, s := range ls[1:] {
		for _, id := range strings.Fields(s) {
			j := slices.Index(route, id)
			if j < 0 {
				continue
			}
			cw := (j - pos + n) % n
			ccw := (pos - j + n) % n
			side := "cw"
			dist := cw
			if ccw <= cw {
				side = "ccw"
				dist = ccw
			}
			out = append(out, fmt.Sprintf("%s:%d", side, dist))
			pos = j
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
