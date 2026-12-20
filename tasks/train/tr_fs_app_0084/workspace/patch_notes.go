package main

import (
	"strings"
)

func readPatchNotes(raw string) []string {

	var ops [][2]string
	var out []string
	for _, line := range records(raw) {
		f := strings.Fields(line)
		if len(f) > 0 && f[0] == "?" {
			for _, first := range f[1:] {
				s := first
				for _, p := range ops {
					if first == p[0] {
						s = p[1]
					}
				}
				out = append(out, first+"="+s)
			}
			continue
		}
		if len(f) == 3 && f[1] == ">" {
			ops = append(ops, [2]string{f[0], f[2]})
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
