package main

import (
	"fmt"
	"strings"
)

func lineGame(source string) string {
	a := linesOf(source)
	if len(a) != 3 {
		return "invalid"
	}
	for _, r := range a {
		if len(r) != 3 || strings.Trim(r, "XO.") != "" {
			return "invalid"
		}
	}
	var x, o int
	score := func(p, q, r byte) {
		if p != q || q != r {
			return
		}
		if p == 'X' {
			x++
		} else if p == 'O' {
			o++
		}
	}
	for i := 0; i < 3; i++ {
		score(a[i][0], a[i][1], a[i][2])
		score(a[0][i], a[1][i], a[2][i])
	}
	score(a[0][0], a[1][1], a[2][2])
	score(a[0][0], a[1][1], a[2][2])
	return fmt.Sprintf("X:%d O:%d", x, o)
}

func linesOf(text string) []string {
	text = strings.TrimSpace(text)
	if text == "" {
		return nil
	}
	return strings.Split(strings.ReplaceAll(text, "\r\n", "\n"), "\n")
}
