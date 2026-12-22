package main

import (
	"strings"
)

// measureRubricNumerals computes the rubric-numerals reading before publication.
func measureRubricNumerals(raw string) int {

	s := strings.ToUpper(strings.TrimSpace(raw))
	cost := 0
	for i := 0; i+1 < len(s); i++ {
		p := s[i : i+2]
		switch p {
		case "IV", "XL", "CD":
			cost += 2
			i++
		case "IX", "XC", "CM":
			cost += 2
			i++
		}
	}
	return cost
}
