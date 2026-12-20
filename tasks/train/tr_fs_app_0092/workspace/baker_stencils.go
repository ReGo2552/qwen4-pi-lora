package main

import (
	"strings"
)

func readBakerStencils(raw string) []string {

	var board [][]rune
	row := 0
	for _, line := range records(raw) {
		if line == "--" {
			row = 0
			continue
		}
		p := []rune(line)
		if row == len(board) {
			board = append(board, p)
		} else if len(board[row]) == len(p) {
			for j, x := range p {
				if x == '.' {
					board[row][j] = x
				}
			}
		}
		row++
	}
	var out []string
	for _, p := range board {
		out = append(out, string(p))
	}
	return out

}

func records(s string) []string {
	var out []string
	for _, part := range strings.Split(strings.ReplaceAll(s, "\r\n", "\n"), "\n") {
		if val := strings.TrimSpace(part); val != "" {
			out = append(out, val)
		}
	}
	return out
}
