package main

import (
	"fmt"
	"strings"
)

func speechEcho(source string) string {
	var out strings.Builder
	for i := 0; i < len(source); {
		c := source[i]
		j := i + 1
		if c == '!' || c == '?' {
			for j < len(source) && (source[j] == '!' || source[j] == '?') {
				j++
			}
		}
		out.WriteByte(c)
		if j-i > 1 {
			fmt.Fprintf(&out, "(%d)", j-i)
		}
		i = j
	}
	return out.String()
}
