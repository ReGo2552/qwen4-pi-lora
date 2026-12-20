package main

import (
	"strconv"
	"strings"
)

func bellChange(source string) string {
	p := linesOf(source)
	if len(p) == 0 {
		return ""
	}
	bells := []rune(p[0])
	for _, v := range numbers(strings.Join(p[1:], " ")) {
		i := v
		if i >= 0 && i+1 < len(bells) {
			bells[i], bells[i+1] = bells[i+1], bells[i]
		}
	}
	return string(bells)
}

func numbers(text string) []int {
	vals := []int{}
	for _, s := range strings.Fields(text) {
		n, err := strconv.Atoi(s)
		if err == nil {
			vals = append(vals, n)
		}
	}
	return vals
}

func linesOf(text string) []string {
	text = strings.TrimSpace(text)
	if text == "" {
		return nil
	}
	return strings.Split(strings.ReplaceAll(text, "\r\n", "\n"), "\n")
}
