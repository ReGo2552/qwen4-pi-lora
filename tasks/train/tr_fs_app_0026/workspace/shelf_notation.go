package main

import (
	"fmt"
	"strconv"
	"strings"
)

func shelfNotation(source string) string {
	last := 0
	out := []string{}
	for _, s := range linesOf(source) {
		p := strings.Split(s, ":")
		if len(p) != 2 {
			continue
		}
		v, e := strconv.Atoi(p[0])
		n, f := strconv.Atoi(p[1])
		if e != nil || f != nil || v < 1 || n < 1 {
			continue
		}
		label := strconv.Itoa(v)
		if v != last {
			label = "~"
		}
		out = append(out, fmt.Sprintf("%s:%d", label, n))
		last = v
	}
	return strings.Join(out, "\n")
}

func linesOf(text string) []string {
	text = strings.TrimSpace(text)
	if text == "" {
		return nil
	}
	return strings.Split(strings.ReplaceAll(text, "\r\n", "\n"), "\n")
}
