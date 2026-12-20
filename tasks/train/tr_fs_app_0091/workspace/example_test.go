package main

import (
	"slices"
	"testing"
)

func TestExamplereadMuseumLeases(t *testing.T) {
	table := []struct {
		source string
		want   []string
	}{
		{"A bowl 2\nA shell 3\nA bowl 2", []string{"A:bowl"}},
	}
	for _, check := range table {
		got := readMuseumLeases(check.source)
		if !slices.Equal(got, check.want) {
			t.Errorf("source %q, got %q; want %q", check.source, got, check.want)
		}
	}
}
