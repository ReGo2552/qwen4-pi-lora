package main

import (
	"slices"
	"testing"
)

func TestExamplereadBottleBeads(t *testing.T) {
	table := []struct {
		source string
		want   []string
	}{
		{"ABABA", []string{"ABABA*1"}},
	}
	for _, check := range table {
		got := readBottleBeads(check.source)
		if !slices.Equal(got, check.want) {
			t.Errorf("source %q, got %q; want %q", check.source, got, check.want)
		}
	}
}
