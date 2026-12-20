package main

import (
	"slices"
	"testing"
)

func TestExamplereadAirtimeTurns(t *testing.T) {
	table := []struct {
		source string
		want   []string
	}{
		{"A 1\nB 5\nA 7\nend 8", []string{"A=5", "B=2"}},
	}
	for _, check := range table {
		got := readAirtimeTurns(check.source)
		if !slices.Equal(got, check.want) {
			t.Errorf("source %q, got %q; want %q", check.source, got, check.want)
		}
	}
}
