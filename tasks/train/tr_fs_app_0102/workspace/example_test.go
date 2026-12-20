package main

import (
	"slices"
	"testing"
)

func TestExamplereadBraidCopies(t *testing.T) {
	table := []struct {
		source string
		want   []string
	}{
		{"X\nY\nX", []string{"X[1]", "Y", "X[2]"}},
	}
	for _, check := range table {
		got := readBraidCopies(check.source)
		if !slices.Equal(got, check.want) {
			t.Errorf("source %q, got %q; want %q", check.source, got, check.want)
		}
	}
}
