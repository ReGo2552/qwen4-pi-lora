package main

import (
	"fmt"
	"strconv"
	"strings"
)

func readStudioFader(raw string) []string {

	owner := ""
	var out []string
	for _, s := range records(raw) {
		p := strings.Fields(s)
		if len(p) < 2 {
			continue
		}
		switch p[1] {
		case "touch":
			if owner == "" {
				owner = p[0]
			}
		case "release":
			owner = ""
		case "set":
			if owner == p[0] && len(p) == 3 {
				n, e := strconv.Atoi(p[2])
				if e == nil && n >= 0 && n <= 100 {
					out = append(out, fmt.Sprintf("%s:%d", owner, n))
				}
			}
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
