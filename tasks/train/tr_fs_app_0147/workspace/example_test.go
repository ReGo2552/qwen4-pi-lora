package main

import (
	"slices"
	"testing"
)

func TestExamplereadPlateStands(t *testing.T) {
	table := []struct {
		source string
		want   []string
	}{
		{"a b c d\nA 2", []string{"A:a,b", "B:c,d"}},
	}
	for _, check := range table {
		got := readPlateStands(check.source)
		if !slices.Equal(got, check.want) {
			t.Errorf("source %q, got %q; want %q", check.source, got, check.want)
		}
	}
}
