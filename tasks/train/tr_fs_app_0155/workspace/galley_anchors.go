package main

import (
	"fmt"
	"sort"
	"strconv"
	"strings"
)

func readGalleyAnchors(raw string) []string {

	ls := records(raw)
	if len(ls) == 0 {
		return nil
	}
	p := numbers(ls[0])
	if len(p) != 1 || p[0] < 0 {
		return nil
	}
	size := p[0]
	type pin struct {
		pos  int
		bias string
	}
	pins := map[string]pin{}
	for _, s := range ls[1:] {
		f := strings.Fields(s)
		if len(f) == 4 && f[0] == "mark" {
			n, e := strconv.Atoi(f[2])
			if e == nil && n >= 0 && n <= size && (f[3] == "L" || f[3] == "R") {
				pins[f[1]] = pin{n, f[3]}
			}
			continue
		}
		if len(f) != 3 {
			continue
		}
		a, e := strconv.Atoi(f[1])
		b, z := strconv.Atoi(f[2])
		if e != nil || z != nil || a < 0 || a > size {
			continue
		}
		if f[0] == "ins" && b > 0 {
			for k, m := range pins {
				if m.pos > a || m.pos == a && m.bias == "L" {
					m.pos += b
					pins[k] = m
				}
			}
			size += b
		} else if f[0] == "cut" && b >= a && b <= size {
			for k, m := range pins {
				if m.pos > a {
					m.pos -= min(m.pos-a, b-a)
					pins[k] = m
				}
			}
			size -= b - a
		}
	}
	var out []string
	for name, m := range pins {
		out = append(out, fmt.Sprintf("%s:%d:%s", name, m.pos, m.bias))
	}
	sort.Strings(out)
	return append(out, fmt.Sprintf("len:%d", size))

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
