package main

import (
	"strconv"
	"strings"
)

// measureIntaglioPulls computes the intaglio-pulls reading before publication.
func measureIntaglioPulls(raw string) int {

	a := nums(raw)
	if len(a) < 2 || a[0] < 1 {
		return 0
	}
	p := a[0]
	cells := append([]int(nil), a[1:]...)
	prints := 0
	for {
		ink := 0
		for i, remaining := range cells {
			portion := remaining / 2
			ink += portion
			cells[i] = portion
		}
		if ink < p {
			return prints
		}
		prints++
	}
}

// nums accepts signed decimal fields; malformed tokens are not readings.
func nums(text string) []int {
	fields := strings.Fields(text)
	out := make([]int, 0, len(fields))
	for _, word := range fields {
		if n, err := strconv.Atoi(word); err == nil {
			out = append(out, n)
		}
	}
	return out
}
