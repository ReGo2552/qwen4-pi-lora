package main

import (
	"errors"
	"strings"
	"unicode"
)

func lex(s string) ([]string, error) {
	var word strings.Builder
	out := []string{}
	quote := rune(0)
	started := false
	runes := []rune(s)
	flush := func() {
		if started {
			out = append(out, word.String())
			word.Reset()
			started = false
		}
	}
	for i := 0; i < len(runes); i++ {
		r := runes[i]
		if r == '\\' && quote != '\'' {
			i++
			if i == len(runes) {
				return nil, errors.New("final backslash")
			}
			if runes[i] == '\n' {
				continue
			}
			started = true
			word.WriteRune(runes[i])
			continue
		}
		if quote != 0 {
			if r == quote {
				quote = 0
			} else {
				word.WriteRune(r)
			}
			continue
		}
		if r == '\'' || r == '"' {
			started = true
			quote = r
			continue
		}
		if r == '#' {
			for i < len(runes) && runes[i] != '\n' {
				i++
			}
			continue
		}
		if unicode.IsSpace(r) {
			flush()
			continue
		}
		started = true
		word.WriteRune(r)
	}
	if quote != 0 {
		return nil, errors.New("open quote")
	}
	flush()
	return out, nil
}
