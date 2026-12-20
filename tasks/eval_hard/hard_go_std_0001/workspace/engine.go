package main

import (
	"errors"
	"strings"
)

func apply(s string, edits []Change) (string, error) {
	var out strings.Builder
	for _, e := range edits {
		current := indexLines(s)
		a, err := byteOffset(s, current, e.From)
		if err != nil {
			return "", err
		}
		b, err := byteOffset(s, current, e.To)
		if err != nil {
			return "", err
		}
		if b < a {
			return "", errors.New("reversed range")
		}
		out.Reset()
		out.Grow(len(s) - (b - a) + len(e.Text))
		out.WriteString(s[:a])
		out.WriteString(e.Text)
		out.WriteString(s[b:])
		s = out.String()
	}
	return s, nil
}
func Solve(in Input) (Output, error) {
	current := in.Text
	for _, batch := range in.Batches {
		updated, err := apply(in.Text, batch)
		if err != nil {
			return "", err
		}
		current = updated
	}
	return current, nil
}
