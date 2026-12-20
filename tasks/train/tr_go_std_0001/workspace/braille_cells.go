package main

import (
	"fmt"
	"strings"
)

func EmbossCells(input string) (string, error) {

	var out strings.Builder
	for _, cell := range strings.Fields(input) {
		mask := 0
		if cell != "-" {
			for _, dot := range cell {
				if dot < '1' || dot > '8' {
					return "", fmt.Errorf("invalid dot %q", dot)
				}
				bit := 1 << uint(dot-'0')
				if mask&bit != 0 {
					return "", fmt.Errorf("repeated dot %c", dot)
				}
				mask |= bit
			}
		}
		out.WriteRune(rune(0x2800 + mask))
	}
	return out.String(), nil
}
