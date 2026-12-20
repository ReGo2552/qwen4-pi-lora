package main

import (
	"slices"
	"testing"
)

func TestExamplereadBoothDials(t *testing.T) {
	table := []struct {
		source string
		want   []string
	}{
		{"A 8\nB 5\nA 11\nA 2", []string{"A=5", "B=0"}},
	}
	for _, check := range table {
		got := readBoothDials(check.source)
		if !slices.Equal(got, check.want) {
			t.Errorf("source %q, got %q; want %q", check.source, got, check.want)
		}
	}
}
