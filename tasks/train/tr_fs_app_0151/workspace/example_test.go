package main

import (
	"slices"
	"testing"
)

func TestExamplereadGrooveTape(t *testing.T) {
	table := []struct {
		source string
		want   []string
	}{
		{"5\n0 3\n2 3", []string{"1:4", "2:1"}},
	}
	for _, check := range table {
		got := readGrooveTape(check.source)
		if !slices.Equal(got, check.want) {
			t.Errorf("source %q, got %q; want %q", check.source, got, check.want)
		}
	}
}
