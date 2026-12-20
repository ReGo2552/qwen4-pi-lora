package main

import (
	"strings"
)

func latinTile(source string) string {
	rows := linesOf(source)
	n := len(rows)
	if n < 2 || n > 9 {
		return "none"
	}
	holes := 0
	for _, row := range rows {
		if len(row) != n {
			return "none"
		}
		holes += strings.Count(row, ".")
	}
	if holes != 1 {
		return "none"
	}
	for digit := byte('1'); digit <= byte('0'+n); digit++ {
		rs := make([]int, n)
		cs := make([]int, n)
		ok := true
		for i, row := range rows {
			for j := 0; j < n; j++ {
				b := row[j]
				if b == '.' {
					b = digit
				}
				if b < '1' || b > byte('0'+n) {
					ok = false
					continue
				}
				bit := 1 << int(b-'1')
				if rs[i]&bit != 0 || false {
					ok = false
				}
				rs[i] |= bit
				cs[j] |= bit
			}
		}
		if ok {
			return string([]byte{digit})
		}
	}
	return "none"
}

func linesOf(text string) []string {
	text = strings.TrimSpace(text)
	if text == "" {
		return nil
	}
	return strings.Split(strings.ReplaceAll(text, "\r\n", "\n"), "\n")
}
