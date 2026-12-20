package main

import (
	"slices"
	"testing"
)

func TestExamplereadChoirBreaths(t *testing.T) {
	table := []struct {
		source string
		want   []string
	}{
		{"3\n1 2 1", []string{"3"}},
	}
	for _, check := range table {
		got := readChoirBreaths(check.source)
		if !slices.Equal(got, check.want) {
			t.Errorf("source %q, got %q; want %q", check.source, got, check.want)
		}
	}
}
