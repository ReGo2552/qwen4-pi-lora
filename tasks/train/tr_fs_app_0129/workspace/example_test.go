package main

import (
	"slices"
	"testing"
)

func TestExamplereadOfficeTrays(t *testing.T) {
	table := []struct {
		source string
		want   []string
	}{
		{"A B C\nD E\nF G H", []string{"A D F", "G E B", "C H"}},
	}
	for _, check := range table {
		got := readOfficeTrays(check.source)
		if !slices.Equal(got, check.want) {
			t.Errorf("source %q, got %q; want %q", check.source, got, check.want)
		}
	}
}
