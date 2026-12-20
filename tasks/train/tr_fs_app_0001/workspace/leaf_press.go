package main

import (
	"strconv"
	"strings"
)

func leafPress(source string) string {
	p := linesOf(source)
	if len(p) != 2 {
		return "invalid"
	}
	n, e := strconv.Atoi(p[0])
	s := p[1]
	if e != nil || n < 0 || n > 5 || s == "" || strings.Trim(s, "AB") != "" {
		return "invalid"
	}
	images := []string{s}
	for i := 0; i < n; i++ {
		var b strings.Builder
		for _, r := range s {
			if r == 'A' {
				b.WriteString("BA")
			} else {
				b.WriteByte('A')
			}
		}
		s = b.String()
		images = append(images, s)
	}
	return strings.Join(images, "\n")
}

func linesOf(text string) []string {
	text = strings.TrimSpace(text)
	if text == "" {
		return nil
	}
	return strings.Split(strings.ReplaceAll(text, "\r\n", "\n"), "\n")
}
