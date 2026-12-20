package main

import (
	"fmt"
	"strconv"
	"strings"
)

func FolioNumber(input string) (string, error) {

	if input == "" || len(input) > 20 {
		return "", fmt.Errorf("bad numeral")
	}
	nums := []int{1000, 900, 500, 400, 100, 90, 50, 40, 10, 9, 5, 4, 1}
	words := []string{"M", "CM", "D", "CD", "C", "XC", "L", "XL", "X", "IX", "V", "IV", "I"}
	left := input
	sum := 0
	for i, w := range words {
		for strings.HasPrefix(left, w) {
			sum += nums[i]
			left = left[len(w):]
		}
	}
	if left != "" || sum > 3999 {
		return "", fmt.Errorf("invalid numeral")
	}
	var canon strings.Builder
	n := sum
	for i, v := range nums {
		for n >= v {
			canon.WriteString(words[i])
			n -= v
		}
	}
	if canon.Len() == 0 {
		return "", fmt.Errorf("noncanonical numeral")
	}
	return strconv.Itoa(sum), nil
}
