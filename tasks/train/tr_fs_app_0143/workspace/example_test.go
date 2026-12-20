package main

import (
	"slices"
	"testing"
)

func TestExamplereadTheatreSquares(t *testing.T) {
	table := []struct {
		source string
		want   []string
	}{
		{"P.#P\nP.PP", []string{"0", "2"}},
	}
	for _, check := range table {
		got := readTheatreSquares(check.source)
		if !slices.Equal(got, check.want) {
			t.Errorf("source %q, got %q; want %q", check.source, got, check.want)
		}
	}
}
