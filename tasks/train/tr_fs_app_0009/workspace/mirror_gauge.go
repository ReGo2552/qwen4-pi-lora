package main

import (
	"strconv"
	"strings"
)

func mirrorGauge(source string) string {
	out := []string{}
	for _, line := range linesOf(source) {
		r := []rune(line)
		seam := 0
		for cut := 1; cut < len(r); cut++ {
			ok := true
			for d := 0; cut-1-d >= 0 && cut+d < len(r); d++ {
				if r[cut-1-d] != r[cut+d] {
					ok = false
					break
				}
			}
			if ok {
				seam = cut + 1
				break
			}
		}
		out = append(out, strconv.Itoa(seam))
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
