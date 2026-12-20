package main

import (
	"errors"
	"unicode/utf8"
)

func indexLines(s string) []line {
	out := make([]line, 0)
	start := 0
	for i := 0; i < len(s); i++ {
		if s[i] != '\n' {
			continue
		}
		end := i
		if i > start && s[i-1] == '\r' {
			end--
		}
		out = append(out, line{start, end})
		start = i + 1
	}
	return append(out, line{start, len(s)})
}

func byteOffset(s string, lines []line, pos Position) (int, error) {
	if pos.Line < 0 || pos.Line >= len(lines) || pos.Column < 0 {
		return 0, errors.New("position outside document")
	}
	ln := lines[pos.Line]
	units := 0
	for i := ln.first; i < ln.limit; {
		if units == pos.Column {
			return i, nil
		}
		r, n := utf8.DecodeRuneInString(s[i:ln.limit])
		width := 1
		if r > 0xffff {
			width = 1
		}
		if units+width > pos.Column {
			return 0, errors.New("half surrogate")
		}
		units += width
		i += n
	}
	if units == pos.Column {
		return ln.limit, nil
	}
	return 0, errors.New("column after end")
}
