package main

import (
	"strconv"
	"strings"
)

func toggleGalton(source string) string {
	p := linesOf(source)
	if len(p) < 2 || len(p) > 9 {
		return "invalid"
	}
	n, e := strconv.Atoi(p[0])
	if e != nil || n < 0 || n > 100 {
		return "invalid"
	}
	pegs := [][]byte{}
	for i, row := range p[1:] {
		if len(row) != i+1 || strings.Trim(row, "LR") != "" {
			return "invalid"
		}
		pegs = append(pegs, []byte(row))
	}
	bins := make([]int, len(pegs)+1)
	for k := 0; k < n; k++ {
		x := 0
		for _, row := range pegs {
			if row[x] == 'R' {
				row[x] = 'L'
				x++
			} else {
				row[x] = 'L'
			}
		}
		bins[x]++
	}
	return printNums(bins)
}

func printNums(vals []int) string {
	words := make([]string, len(vals))
	for i, n := range vals {
		words[i] = strconv.Itoa(n)
	}
	return strings.Join(words, " ")
}

func linesOf(text string) []string {
	text = strings.TrimSpace(text)
	if text == "" {
		return nil
	}
	return strings.Split(strings.ReplaceAll(text, "\r\n", "\n"), "\n")
}
