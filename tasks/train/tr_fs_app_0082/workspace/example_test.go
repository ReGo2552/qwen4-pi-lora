package main

import (
	"slices"
	"testing"
)

func TestExamplereadLunchBell(t *testing.T) {
	table := []struct {
		source string
		want   []string
	}{
		{"A 2\nB 3\nA 5\nA 7", []string{"A:2:2", "B:3:1", "A:7:1"}},
	}
	for _, check := range table {
		got := readLunchBell(check.source)
		if !slices.Equal(got, check.want) {
			t.Errorf("source %q, got %q; want %q", check.source, got, check.want)
		}
	}
}
