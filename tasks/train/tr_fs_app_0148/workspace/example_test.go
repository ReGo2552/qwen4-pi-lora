package main

import (
	"slices"
	"testing"
)

func TestExamplereadScoreFlags(t *testing.T) {
	table := []struct {
		source string
		want   []string
	}{
		{"A X 1\nB X 8\nC X 8", []string{"X:8/1"}},
	}
	for _, check := range table {
		got := readScoreFlags(check.source)
		if !slices.Equal(got, check.want) {
			t.Errorf("source %q, got %q; want %q", check.source, got, check.want)
		}
	}
}
