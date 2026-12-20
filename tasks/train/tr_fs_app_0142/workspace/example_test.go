package main

import (
	"slices"
	"testing"
)

func TestExamplereadRibbonKeys(t *testing.T) {
	table := []struct {
		source string
		want   []string
	}{
		{"A x x y\nB y", []string{"A:x", "B:-"}},
	}
	for _, check := range table {
		got := readRibbonKeys(check.source)
		if !slices.Equal(got, check.want) {
			t.Errorf("source %q, got %q; want %q", check.source, got, check.want)
		}
	}
}
