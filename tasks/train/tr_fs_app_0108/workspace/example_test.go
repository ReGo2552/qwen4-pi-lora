package main

import (
	"slices"
	"testing"
)

func TestExamplereadDutyChain(t *testing.T) {
	table := []struct {
		source string
		want   []string
	}{
		{"A B\nB C", []string{"A:C", "B:C"}},
	}
	for _, check := range table {
		got := readDutyChain(check.source)
		if !slices.Equal(got, check.want) {
			t.Errorf("source %q, got %q; want %q", check.source, got, check.want)
		}
	}
}
