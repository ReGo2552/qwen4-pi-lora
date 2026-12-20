package main

import (
	"strconv"
	"strings"
)

func phoneKeypad(source string) string {
	groups := []string{"ABC", "DEF", "GHI", "JKL", "MNO", "PQRS", "TUV", "WXYZ"}
	out := []string{}
	for _, c := range strings.ToUpper(source) {
		if c == ' ' {
			out = append(out, "0")
			continue
		}
		for k, s := range groups {
			j := strings.IndexRune(s, c)
			if j >= 0 {
				out = append(out, strings.Repeat(strconv.Itoa(k+2), j))
				break
			}
		}
	}
	return strings.Join(out, "|")
}
